import { defineStore } from "pinia";
import { RepoSearch } from "../../wailsjs/go/main/App";
import { useConfigStore } from "./config";

export type Repo = {
  name: string;
  lastDeployedVersion: string;
  latestVersion: string;
  targetVersion: string;
  untaggedCommits: number;
  selected?: boolean;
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
    addRepos(repos: Repo[]) {
      repos.forEach((repo) => this.addRepo(repo));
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
    async repoSearch(searchTerm: string): Promise<{ results?: Repo[]; error?: string; }> {
      try {
        const config = useConfigStore();
        const results = await RepoSearch(config.githubToken, searchTerm);

        const availableForSelection = results.reduce<Repo[]>((acc, current) => {
          const alreadySelected = this.repos.find(repo => repo.name === current.name);
          if (alreadySelected) return acc;

          acc.push({ ...current, selected: false });
          return acc;
        }, []);

        return { results: availableForSelection };
      } catch (err) {
        console.error(err);
        return { error: 'Failed to perform search, please ensure you have shared the correct token with valid permissions.' };
      }
    }
  },
});
