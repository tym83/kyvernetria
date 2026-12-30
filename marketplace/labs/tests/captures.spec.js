// Pictures of the handbook and of solved labs, for the documentation. They
// are taken only when asked for: CAPTURES=1 run.sh captures.
import { expect, test } from "@playwright/test";

test.skip(!process.env.CAPTURES, "only on request");

const shot = (page, name, info) => page.screenshot({ path: `/shots/${name}-${info.project.name}.png`, fullPage: false });

async function open(page, lab) {
  await page.goto(`/lab/${lab}.html`);
  await expect(page.locator("body")).toHaveAttribute("data-ready", "true");
}

test("@captures", async ({ page }, info) => {
  const press = (name) => page.getByRole("button", { name, exact: true }).click();
  const run = async (command) => { await page.locator("#command").fill(command); await page.locator("#command").press("Enter"); };

  for (const [path, name] of [["/handbook/", "handbook"], ["/handbook/cozystack.html", "handbook-cozystack"], ["/handbook/research.html", "handbook-research"], ["/lab/", "labs"]]) {
    await page.goto(path);
    await shot(page, name, info);
  }

  await open(page, "mosaic");
  await press("Boot a cluster");
  for (const nodes of ["3", "5", "6"]) {
    await page.locator("#nodes").fill(nodes);
    await press("Boot 1000 clusters of this size");
    await expect(page.locator("#counts tbody tr", { hasText: new RegExp(`^${nodes}\\s*1000`) })).toBeVisible();
  }
  await page.locator("#cluster").scrollIntoViewIfNeeded();
  await page.locator("#answer").scrollIntoViewIfNeeded();
  await shot(page, "lab-mosaic", info);

  await open(page, "escape");
  await press("Finish the upgrade");
  for (let i = 0; i < 5; i++) await press("Crash after 10 seconds");
  await page.locator("#log").scrollIntoViewIfNeeded();
  await shot(page, "lab-escape", info);

  await open(page, "immunity");
  await run("kubectl apply -f flannel.yaml");
  await run("kubectl label namespace kube-flannel kyvernetria.io/self=true");
  await run("kubectl apply -f flannel.yaml");
  await page.locator("#cluster").scrollIntoViewIfNeeded();
  await shot(page, "lab-immunity", info);

  await open(page, "no-brute-force");
  await run("kubectl delete pod importer-0 --force --grace-period=0");
  await run("kubectl annotate pod importer-0 kyvernetria.io/discussed=true");
  await run("kubectl delete pod importer-0 --force --grace-period=0");
  await shot(page, "lab-no-brute-force", info);

  await open(page, "apgar");
  await press("Deliver");
  await page.locator("#scores").scrollIntoViewIfNeeded();
  await shot(page, "lab-apgar", info);

  await open(page, "voices");
  await page.locator("#region").selectOption("Southeast Asia");
  await press("Raden Adjeng Kartini");
  await shot(page, "lab-voices", info);
});
