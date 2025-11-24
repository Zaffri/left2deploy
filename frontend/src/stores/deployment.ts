import { defineStore } from "pinia";

export type Repo = {
  name: string;
  lastDeployedVersion: string;
  latestVersion: string;
  targetVersion: string;
};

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
    updateRepoVersion(repoName: string, newVersion: string) {
      const targetRepo = this.repos.find((repo) => repo.name === repoName);
      if (targetRepo) {
        targetRepo.lastDeployedVersion = newVersion;
      }
    },
    updateTargetVersion(repoName: string, newVersion: string) {
      const targetRepo = this.repos.find((repo) => repo.name === repoName);
      if (targetRepo) {
        targetRepo.targetVersion = newVersion;
      }
    },
    removeRepo(repoName: string) {
      this.repos = this.repos.filter((repo) => repo.name !== repoName);
    },
  },
});
