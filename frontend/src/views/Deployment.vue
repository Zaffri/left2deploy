<script setup lang="ts">
import { useModalStore } from "../stores/modal";
import { useDeploymentStore } from "../stores/deployment";
import router from "../router";
import Button from "../components/Button.vue";
import { computed } from "vue";
import Info from "../components/Info.vue";

const modalStore = useModalStore();
const deploymentStore = useDeploymentStore();

function handleCurrentVersionChange(
  repoName: string,
  event: EventTarget | null,
) {
  if (event && "value" in event && typeof event.value === "string") {
    deploymentStore.updateRepoVersion(repoName, event.value);
  }
}

function handleTargetVersionChange(
  repoName: string,
  event: EventTarget | null,
) {
  if (event && "value" in event && typeof event.value === "string") {
    deploymentStore.updateTargetVersion(repoName, event.value);
  }
}

function removeRepo(repoName: string) {
  deploymentStore.removeRepo(repoName);
}

const validDeploymentData = computed(() => {
  if (!deploymentStore.repos.length) return false;

  const containsInvalidRepo = deploymentStore.repos.some(repo => {
    return !repo.lastDeployedVersion || !repo.targetVersion;
  });

  return containsInvalidRepo ? false : true;
});

function untaggedMessage(code: number) {
  const mapping = {
    0: '',
    1: 'Warning: this repo has untagged commits i.e. commits that are not yet assigned to a release',
    2: 'Warning: unable to determine whether or not there are untagged commits i.e. commits that are not yet assigned to a release',
  } as const;
  return code in mapping ? mapping[code as keyof typeof mapping] : '';
}
</script>

<template>
  <div class="w-full">
    <div class="flex justify-between pt-4">
      <div>
        <Button
          label="Add repo"
          @click="modalStore.activateModal('ModalAddRepo')"
        />
      </div>

      <div>
        <Button
          v-if="validDeploymentData"
          label="Check deployment"
          type="primary"
          @click="router.push({ name: 'Report' })"
        />
      </div>
    </div>

    <div
      v-for="repo in deploymentStore.repos"
      :key="repo.name"
      class="w-full mt-6 bg-white p-6 rounded-lg shadow-xl"
    >
      <div class="flex justify-between">
        <h2
          class="text-xl font-semibold text-gray-600 mb-4 border-b border-b-zinc-200 pb-2"
        >
          Repo: {{ repo.name }}
        </h2>

        <div>
          <Button
            label="X"
            type="tertiary"
            @click="removeRepo(repo.name)"
          />
        </div>
      </div>

      <div
        v-if="repo.untaggedCommits"
        class="flex-1"
      >
        <Info :text="untaggedMessage(repo.untaggedCommits)" />
      </div>

      <div class="flex space-x-6">
        <div class="flex-1">
          <label
            for="current-version"
            class="block text-sm font-medium text-gray-700 mb-1"
          >
            Current version
          </label>
          <div class="flex items-center space-x-2">
            <Button
              label="Fetch"
              type="tertiary"
            />
            <input
              id="current-version"
              type="text"
              :value="repo.lastDeployedVersion"
              placeholder="Enter current version"
              class="block w-full rounded-md border-gray-300 shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm p-2 border"
              @input="
                handleCurrentVersionChange(
                  repo.name,
                  $event.target,
                )
              "
            >
          </div>
        </div>

        <div class="flex-1">
          <label
            for="target-version"
            class="block text-sm font-medium text-gray-700 mb-1"
          >
            Target version
          </label>
          <input
            id="target-version"
            type="text"
            :value="repo.targetVersion"
            placeholder="Enter target deployment version"
            class="block w-full rounded-md border-gray-300 shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm p-2 border"
            @input="
              handleTargetVersionChange(repo.name, $event.target)
            "
          >
        </div>
      </div>
    </div>
  </div>
</template>
