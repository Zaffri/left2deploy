import { defineStore } from "pinia";
import { GetGithubToken, StoreGithubToken } from "../../wailsjs/go/main/App";

const state = () => ({
  githubToken: "",
  error: "",
});

export const useConfigStore = defineStore("config", {
  state,
  actions: {
    async setGithubToken(val: string) {
      try {
        this.error = '';
        await StoreGithubToken(val);
        this.githubToken = val;
      } catch(err) {
        const errorMessage = typeof err === 'string' ? err : 'unable to store github token';
        this.error = errorMessage;
      }
    },
    async getGithubToken() {
      try {
        this.error = '';
        const token = await GetGithubToken();
        this.githubToken = token;
      } catch (err) {
        const errorMessage = typeof err === 'string' ? err : 'unable to get github token';
        this.error = errorMessage;
      }
    }
  },
});
