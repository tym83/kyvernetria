# Kyvernetria Lab

Six exercises that run Kyvernetria's own code in the browser. Each has a goal and a button that checks the state you have reached.

| Exercise | What you do | Whose code it runs |
|---|---|---|
| The mosaic | Find how many control plane nodes it takes for both builds of kube-apiserver to meet in one cluster | x-inactivation |
| Escape | Make a crashing node change its build, and change it back | x-inactivation |
| Immunity | Heal a pod until it is admitted, and mark a namespace as the cluster's own | the Immunity admission plugin |
| Let's talk first | Empty a namespace without cutting anybody off | the NoBruteForce admission plugin and the changed Pod defaults |
| The first five minutes | Correct a Deployment until it scores at least 9 | the Apgar score of the gestation controller |
| Voices | Read stories from five regions and repair a file | the `voices` package and its data |

The code is compiled to WebAssembly from the patched Kubernetes tree. The nodes, clocks, and pods around it are simulated in the browser tab, and each page says which. Nothing is loaded from other hosts, and your progress stays in your browser.

Leave `host` empty to reach the labs through the Service `kyvernetria-lab-<name>`, or set it to publish them through an Ingress.
