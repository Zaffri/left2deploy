import { createMemoryHistory, createRouter } from "vue-router";
import Setup from "./views/Setup.vue";
import Deployment from "./views/Deployment.vue";
import Report from "./views/Report.vue";
import Configure from "./views/Configure.vue";

const routes = [
  {
    component: Setup,
    path: "/",
    name: "Setup",
  },
  {
    component: Deployment,
    path: "/deployment",
    name: "Deployment",
  },
  {
    component: Report,
    path: "/report",
    name: "Report",
  },
  {
    component: Configure,
    path: "/configure",
    name: "Configure",
  },
];

const router = createRouter({
  routes,
  history: createMemoryHistory(),
});

export default router;
