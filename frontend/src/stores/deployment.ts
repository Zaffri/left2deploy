import { defineStore } from "pinia";

interface Repo {
  name: string;
}

const state = (): {
  repos: Repo[];
} => ({
  repos: [
    {
      name: "codebase-one",
    },
    {
      name: "codebase-two",
    },
  ],
});

export const useDeploymentStore = defineStore("deployment", {
  state,
  actions: {
    addRepo(repo: Repo) {
      this.repos.push(repo);
    },
  },
});
