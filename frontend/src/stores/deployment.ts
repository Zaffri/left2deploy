import { defineStore } from "pinia";

interface Repo {
  name: string;
}

const state = (): {
  repos: Repo[];
} => ({
  repos: [],
});

export const useDeploymentStore = defineStore("deployment", {
  state,
  actions: {
    addRepo(newRepo: Repo) {
      const exists = this.repos.find((repo) => repo.name === newRepo.name);
      if (exists) {
        return { error: "Already exists" };
      }
      this.repos.push(newRepo);
      return { ok: true };
    },
  },
});
