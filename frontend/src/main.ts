import { createApp } from "vue";
import { createMemoryHistory, createRouter } from "vue-router";
import { createPinia } from "pinia";
import App from "./App.vue";
import Deployment from "./views/Deployment.vue";
import "./style.css";

const routes = [
  {
    component: Deployment,
    path: "/",
  },
];

const router = createRouter({
  routes,
  history: createMemoryHistory(),
});

const piniaStore = createPinia();
const app = createApp(App);

app.use(router);
app.use(piniaStore);
app.mount("#app");
