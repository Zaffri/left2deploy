<script setup lang="ts">
import { ref } from "vue";
import { useDeploymentStore } from "../stores/deployment";
import { useModalStore } from "../stores/modal";
import Button from "./Button.vue";

const modalStore = useModalStore();
const deploymentStore = useDeploymentStore();
const repoName = ref("");

function addRepo(name: string) {
    if (name) {
        deploymentStore.addRepo({ name });
        modalStore.deactiveModal();
    }
}
</script>

<template>
    <div>
        <h3 class="text-lg font-semibold text-gray-800 mb-3">
            Search for repo
        </h3>

        <div class="mb-4">
            <input
                type="text"
                v-model="repoName"
                placeholder="Search..."
                class="w-full p-2 border border-gray-300 rounded-md focus:ring-indigo-500 focus:border-indigo-500 text-sm"
            />
        </div>

        <div class="flex justify-end space-x-2">
            <Button @click="modalStore.deactiveModal()" label="Cancel" />
            <Button @click="addRepo(repoName)" label="Add" type="primary" />
        </div>
    </div>
</template>
