<script setup lang="ts">
import { ref } from "vue";
import { useModalStore } from "../stores/modal";
import { useDeploymentStore } from "../stores/deployment";
import Button from "../components/Button.vue";

const modalStore = useModalStore();
const deploymentStore = useDeploymentStore();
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
                <Button label="Check deployment" type="primary" />
            </div>
        </div>

        <div
            v-for="repo in deploymentStore.repos"
            class="w-full mt-6 bg-white p-6 rounded-lg shadow-xl"
        >
            <h2
                class="text-xl font-semibold text-gray-600 mb-4 border-b border-b-zinc-200 pb-2"
            >
                Repo: {{ repo.name }}
            </h2>

            <div class="flex space-x-6">
                <div class="flex-1">
                    <label
                        for="field-one"
                        class="block text-sm font-medium text-gray-700 mb-1"
                    >
                        Current version
                    </label>
                    <div class="flex items-center space-x-2">
                        <Button label="Fetch" type="tertiary" />
                        <input
                            type="text"
                            id="field-one"
                            placeholder="Enter current version"
                            class="block w-full rounded-md border-gray-300 shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm p-2 border"
                        />
                    </div>
                </div>

                <div class="flex-1">
                    <label
                        for="field-two"
                        class="block text-sm font-medium text-gray-700 mb-1"
                    >
                        Target version
                    </label>
                    <input
                        type="text"
                        id="field-two"
                        placeholder="Enter target deployment version"
                        class="block w-full rounded-md border-gray-300 shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm p-2 border"
                    />
                </div>
            </div>
        </div>
    </div>
</template>
