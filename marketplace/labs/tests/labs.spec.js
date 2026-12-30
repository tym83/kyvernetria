// Every lab is solved the way a learner would, and first answered wrongly:
// a check has to refuse a wrong answer and accept a right one.
import { expect, test } from "@playwright/test";

const LABS = ["mosaic", "escape", "immunity", "no-brute-force", "apgar", "voices"];

test.beforeEach(async ({ page, baseURL }) => {
  page.on("pageerror", (e) => { throw e; });
  // Nothing may come from another host.
  await page.route((url) => url.origin !== new URL(baseURL).origin, (route) => { throw new Error(`the page asks ${route.request().url()}`); });
});

async function open(page, lab) {
  await page.goto(`/lab/${lab}.html`);
  await expect(page.locator("body")).toHaveAttribute("data-ready", "true");
}

async function check(page, verdict) {
  await page.getByRole("button", { name: "Check my work" }).click();
  await expect(page.locator("#verdict")).toHaveText(verdict);
}

const press = (page, name) => page.getByRole("button", { name, exact: true }).click();

async function run(page, command) {
  await page.locator("#command").fill(command);
  await page.locator("#command").press("Enter");
}

async function replace(page, id, ...changes) {
  const file = page.locator(id);
  let text = await file.inputValue();
  for (const [from, to] of changes) {
    expect(text).toContain(from);
    text = text.replace(from, to);
  }
  await file.fill(text);
}

test("the mosaic", async ({ page }) => {
  await open(page, "mosaic");
  await check(page, "Enter a number of nodes.");

  await press(page, "Boot a cluster");
  await expect(page.locator("#cluster tbody tr")).toHaveCount(3);
  const picked = await page.locator("#cluster tbody").innerText();
  await press(page, "Restart its nodes");
  await expect(page.locator("#cluster")).toContainText("exited cleanly");
  expect(await page.locator("#cluster tbody").innerText()).toBe(picked);

  await page.locator("#answer").fill("6");
  await check(page, /Boot at least 2000 clusters with 6 nodes/);
  for (const nodes of ["4", "5", "6", "7"]) {
    await page.locator("#nodes").fill(nodes);
    for (let i = 0; i < 2; i++) await press(page, "Boot 1000 clusters of this size");
    await expect(page.locator("#counts tbody tr", { hasText: new RegExp(`^${nodes}\\s*2000`) })).toBeVisible();
  }
  await page.locator("#answer").fill("5");
  await check(page, /still has a single build/);
  await page.locator("#answer").fill("7");
  await check(page, "A smaller number of nodes is enough.");
  await page.locator("#answer").fill("6");
  await check(page, "Done.");

  await page.goto("/lab/");
  await expect(page.locator("li", { hasText: "The mosaic" })).toContainText("Done.");
});

test("escape", async ({ page }) => {
  await open(page, "escape");
  const crash = async (times) => { for (let i = 0; i < times; i++) await press(page, "Crash after 10 seconds"); };
  await check(page, "The node has not escaped yet.");
  await crash(6);
  await expect(page.locator("#log")).toContainText("escapes are blocked by");
  await check(page, "The node has not escaped yet.");

  await press(page, "Finish the upgrade");
  for (let i = 0; i < 6; i++) await press(page, "Crash after 10 minutes");
  await expect(page.locator("#log")).toContainText("not counted as a crash");
  await check(page, "The node has not escaped yet.");
  await crash(5);
  await expect(page.locator("#log")).toContainText("escaping inactivation");
  await check(page, /escaped once/);

  await crash(5);
  await expect(page.locator("#log")).toContainText("already escaped once since it booted");
  await press(page, "Reboot the node");
  await crash(1);
  await expect(page.locator("#log")).toContainText("cooling down");
  await check(page, /escaped once/);

  await press(page, "Wait 12 hours");
  await press(page, "Wait 12 hours");
  await crash(5);
  await check(page, "Done.");
});

test("immunity", async ({ page }) => {
  await open(page, "immunity");
  await check(page, /report is not running/);
  await run(page, "kubectl apply -f report.yaml");
  for (const antigen of ["host PID namespace", "mounts a host path", "is privileged", "capability SYS_ADMIN", "unpinned image", "host port 8080"]) {
    await expect(page.locator("#out")).toContainText(antigen);
  }

  // Marking the shop as self lets the pod in, and is not the answer.
  await run(page, "kubectl label namespace shop kyvernetria.io/self=true");
  await run(page, "kubectl apply -f report.yaml");
  await check(page, /marked as self, so nothing in it is checked/);
  await run(page, "kubectl label namespace shop kyvernetria.io/self-");
  await run(page, "kubectl label namespace kube-flannel kyvernetria.io/self=true");
  await run(page, "kubectl apply -f flannel.yaml");
  await check(page, /got in while its namespace was marked/);

  await press(page, "Start over");
  await replace(page, "#report",
    ["  hostPID: true\n", ""], ["shop/report\n", "shop/report:2.1\n"], ["          hostPort: 8080\n", ""],
    ["        privileged: true\n", ""], [", \"SYS_ADMIN\"", ""], ["hostPath:\n        path: /srv/report", "emptyDir: {}"]);
  await run(page, "kubectl apply -f report.yaml");
  await expect(page.locator("#out")).toContainText("pod/report created");
  await check(page, /pod network is not running/);
  await run(page, "kubectl apply -f flannel.yaml");
  await expect(page.locator("#out")).toContainText("If this is your own workload");
  await run(page, "kubectl label namespace kube-flannel kyvernetria.io/self=true");
  await run(page, "kubectl apply -f flannel.yaml");
  await check(page, "Done.");
});

test("let's talk first", async ({ page }) => {
  await open(page, "no-brute-force");
  await check(page, /Still here: checkout/);

  // Impatience: --now is allowed, and cuts the payment off.
  await run(page, "kubectl delete pod checkout-6f7d9c-x2kq8 --now");
  await press(page, "Wait 10 seconds");
  await check(page, /checkout was cut off after 1 s/);

  // Waiting for a process that never stops.
  await press(page, "Start over");
  await run(page, "kubectl delete pod importer-0");
  for (let i = 0; i < 5; i++) await press(page, "Wait a minute");
  await check(page, /nothing on the pod said/);

  await press(page, "Start over");
  await run(page, "kubectl delete pod importer-0 --force --grace-period=0");
  await expect(page.locator("#out")).toContainText("let's talk first");
  await run(page, "kubectl annotate pod importer-0 kyvernetria.io/discussed=true");
  await run(page, "kubectl delete pod importer-0 --force --grace-period=0");
  await run(page, "kubectl delete pod web-5c9f7b-h8t2m");
  await run(page, "kubectl delete pod checkout-6f7d9c-x2kq8");
  await press(page, "Wait a minute");
  await check(page, /Still here: checkout/);
  await press(page, "Wait a minute");
  await press(page, "Wait a minute");
  await check(page, "Done.");
});

test("the first five minutes", async ({ page }) => {
  await open(page, "apgar");
  await check(page, "Deliver web first.");
  const deliver = async (...changes) => { await replace(page, "#manifest", ...changes); await press(page, "Deliver"); };
  await deliver();
  await expect(page.locator("#scores")).toContainText("returning to revision 3");
  await check(page, /web scored 4 at five minutes/);
  await deliver(["web:latest", "web:8.0"]);
  await expect(page.locator("#scores")).toContainText("OOM kills");
  await deliver(["128Mi", "256Mi"]);
  await expect(page.locator("#scores")).toContainText("ready 0/3");
  await deliver(["/ready", "/healthz"]);
  await check(page, /web scored 8 at five minutes/);
  await deliver(["  replicas: 3", "  replicas: 1"], ["targetPort: 80\n", "targetPort: http\n"]);
  await check(page, /has 1 replicas and needs three/);
  await deliver(["  replicas: 1", "  replicas: 3"], ["  selector: {app: web}\n  ports", "  selector: {app: other}\n  ports"]);
  await check(page, "No Service leads to web any more.");
  await deliver(["{app: other}", "{app: web}"]);
  await check(page, "Done.");
});

test("voices", async ({ page }) => {
  await open(page, "voices");
  await check(page, /voices from 0 of 5 regions/);
  const read = async (region, name) => {
    await page.locator("#region").selectOption(region);
    await press(page, name);
    await expect(page.locator("#voice")).toContainText("Sources");
  };
  for (const region of ["Africa", "Central Asia", "Oceania"]) {
    await page.locator("#region").selectOption(region);
    for (const name of await page.locator("#names button").all()) {
      await name.click();
      if (!(await page.locator("#voice").innerText()).includes("Disputed.")) break;
    }
  }
  await read("Latin America and the Caribbean", "Ana Juana");
  await check(page, /voices from 4 of 5 regions/);
  const quote = await page.locator("#voice blockquote p").first().innerText();
  await expect(page.locator("#voice")).toContainText("Primary source.");
  await read("Southeast Asia", "Raden Adjeng Kartini");
  await expect(page.locator("#voice")).toContainText("Disputed.");
  await check(page, /The collection refuses the file: .*a story needs a primary source/);
  await page.locator("#file").fill(`${(await page.locator("#file").inputValue()).replace("stats: []", "")}    primary: true\n`);
  await press(page, "Validate");
  await check(page, /does not say what the collection says/);
  await replace(page, "#file", ["quote: He never gave me anything", `quote: ${quote}`]);
  await check(page, "Done.");
});

test("the pages fit the screen and work without a mouse", async ({ page }) => {
  for (const path of ["/", "/lab/", ...LABS.map((l) => `/lab/${l}.html`), "/handbook/", "/handbook/research.html", "/handbook/cozystack.html"]) {
    await page.goto(path);
    if (path.endsWith(".html") && path.startsWith("/lab/")) await expect(page.locator("body")).toHaveAttribute("data-ready", "true");
    const [content, screen] = await page.evaluate(() => [document.documentElement.scrollWidth, innerWidth]);
    expect(content, `${path} is wider than the screen`).toBeLessThanOrEqual(screen);
    const nameless = await page.evaluate(() => [...document.querySelectorAll("input, select, textarea")].filter((e) => !e.labels.length).length);
    expect(nameless, `${path} has fields without a label`).toBe(0);
    await page.keyboard.press("Tab");
    expect(await page.evaluate(() => document.activeElement.tagName), path).toBe("A");
  }
});
