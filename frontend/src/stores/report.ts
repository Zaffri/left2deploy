import { defineStore } from "pinia";
import { GetReportData } from "../../wailsjs/go/main/App";
import { useDeploymentStore } from "./deployment";
import { useConfigStore } from "./config";

type ReportData = Record<
  string,
  {
    codebases: string[];
    breakingChanges: string[];
  }
>;

const state = (): {
  reportData: ReportData;
  error: string;
} => ({
  reportData: {},
  error: '',
});

export const useReportStore = defineStore("report", {
  state,
  actions: {
    async getReportData() {
      try {
        this.error = '';
        const configStore = useConfigStore();
        const deploymentStore = useDeploymentStore();

        const data = await GetReportData(configStore.githubToken, deploymentStore.repos);
        this.reportData = data;
      } catch (err) {
        const errorMessage = typeof err === 'string' ? err : 'unable to get github token';
        this.error = errorMessage;
      }
    }
  },
});
