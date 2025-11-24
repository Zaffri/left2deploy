<script setup lang="ts">
import { ref } from "vue";
import { useModalStore } from "../stores/modal";
import { useDeploymentStore } from "../stores/deployment";
import router from "../router";
import Button from "../components/Button.vue";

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
</script>

<template>
    <div class="w-full">
        <div class="flex justify-between pt-4">
            <div>
                <Button
                    @click="modalStore.activateModal('ModalAddRepo')"
                    label="Add repo"
                />
            </div>

            <div>
                <Button
                    @click="router.push({ name: 'Report' })"
                    label="Check deployment"
                    type="primary"
                />
            </div>
        </div>

        <div
            v-for="repo in deploymentStore.repos"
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
                        @click="removeRepo(repo.name)"
                        label="X"
                        type="tertiary"
                    />
                </div>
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
                        <Button label="Fetch" type="tertiary" />
                        <input
                            type="text"
                            :value="repo.lastDeployedVersion"
                            @input="
                                handleCurrentVersionChange(
                                    repo.name,
                                    $event.target,
                                )
                            "
                            id="current-version"
                            placeholder="Enter current version"
                            class="block w-full rounded-md border-gray-300 shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm p-2 border"
                        />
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
                        type="text"
                        :value="repo.targetVersion"
                        @input="
                            handleTargetVersionChange(repo.name, $event.target)
                        "
                        id="target-version"
                        placeholder="Enter target deployment version"
                        class="block w-full rounded-md border-gray-300 shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm p-2 border"
                    />
                </div>
            </div>
        </div>
    </div>
</template>
