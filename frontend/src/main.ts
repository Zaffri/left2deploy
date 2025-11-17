import { createApp } from "vue";
import { createMemoryHistory, createRouter } from "vue-router";
import App from "./App.vue";
import Setup from "./views/Setup.vue";
import "./style.css";

const routes = [
  {
    component: Setup,
    path: "/",
  },
];

const router = createRouter({
  routes,
  history: createMemoryHistory(),
});

const app = createApp(App);
app.use(router);
app.mount("#app");
