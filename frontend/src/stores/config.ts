import { defineStore } from "pinia";

const state = () => ({
  githubToken: "",
});

export const useConfigStore = defineStore("config", {
  state,
  actions: {
    setGithubToken(val: string) {
      this.githubToken = val;
    },
  },
});
