import { createMemoryHistory, createRouter } from "vue-router";
import Deployment from "./views/Deployment.vue";
import Report from "./views/Report.vue";

const routes = [
  {
    component: Deployment,
    path: "/",
    name: "Deployment",
  },
  {
    component: Report,
    path: "/report",
    name: "Report",
  },
];

const router = createRouter({
  routes,
  history: createMemoryHistory(),
});

export default router;
