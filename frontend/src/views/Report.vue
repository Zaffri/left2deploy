<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useDeploymentStore } from "../stores/deployment";
import { useReportStore } from "../stores/report";
import router from "../router";
import LoadingIcon from "../components/LoadingIcon.vue";
import Button from "../components/Button.vue";

const isLoading = ref(true);
const deploymentStore = useDeploymentStore();
const reportStore = useReportStore();

async function getReportData() {
  isLoading.value = true;
  await reportStore.getReportData();
  isLoading.value = false;
}

// TODO: move to store getter
const tickets = computed(() => {
  const prepared = Object.entries(reportStore.reportData).map(([key, value]) => {
    return {
      name: key,
      codebases: value.codebases,
      breakingChanges: value.breakingChanges,
    };
  });
  return prepared;
});

onMounted(() => {
  getReportData();
});
</script>

<template>
  <div class="w-full">
    <div v-if="reportStore.error">
      <p class="mt-20 text-center">
        Failed to retrieve report data, please try again
      </p>
      <div>
        <Button
          label="Go back"
          type="primary"
          @click="router.push({ name: 'Deployment' })"
        />
      </div>
    </div>

    <div
      v-else-if="isLoading"
      class="flex justify-center items-center h-screen"
    >
      <LoadingIcon />
    </div>

    <div
      v-else
      class="pt-4"
    >
      <div class="flex justify-between">
        <div class="flex justify-between gap-x-4 p-4 bg-white shadow-lg rounded-lg">
          <div
            v-for="repo in deploymentStore.repos"
            :key="repo.name"
          >
            <div class="text-sm text-gray-700 border-r border-gray-300 pr-4">
              {{ repo.name }}
            </div>
            <div class="text-sm text-blue-600">
              {{ repo.lastDeployedVersion }} &rarr; {{ repo.targetVersion }}
            </div>
          </div>
        </div>

        <Button
          label="Back"
          type="primary"
          @click="router.push({ name: 'Deployment' })"
        />
      </div>
      <div class="p-4 mt-6 bg-white shadow-lg rounded-lg">
        <h2 class="text-xl font-bold mb-4 text-gray-800">
          All tickets
        </h2>

        <span
          v-for="ticket in tickets"
          :key="ticket.name"
          class="ml-4 text-xs font-medium text-indigo-100 bg-indigo-500 px-2 py-0.5 rounded-full"
        >
          {{ ticket.name }}
        </span>
      </div>

      <div class="p-4 mt-6 bg-white shadow-lg rounded-lg">
        <h2 class="text-xl font-bold mb-4 text-gray-800">
          Breakdown
        </h2>

        <div class="space-y-3">
          <div
            v-for="ticket in tickets"
            :key="ticket.name"
            class="p-3 bg-gray-50 border border-gray-200 rounded-md"
          >
            <div>
              <div class="flex justify-between font-semibold">
                <div class="text-indigo-600">
                  {{ ticket.name }}
                </div>
                <div class="ml-4 text-gray-400">
                  {{ ticket.codebases.join(", ") }}
                </div>
              </div>
              <div class="mt-1 text-sm text-gray-600">
                <div v-if="ticket.breakingChanges.length === 0">
                  No breaking changes
                </div>
                <div
                  v-for="(
                    breakingChange, index
                  ) in ticket.breakingChanges"
                  :key="breakingChange"
                >
                  <span class="font-medium">Breaking change:</span>
                  {{ breakingChange }}
                  <hr
                    v-if="
                      ticket.breakingChanges.length !==
                        index + 1
                    "
                    class="border-t border-gray-300 my-3"
                  >
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
