<script setup lang="ts">
import { ref } from "vue";
import { useDeploymentStore, type Repo } from "../stores/deployment";
import { useModalStore } from "../stores/modal";
import Button from "./Button.vue";
import LoadingIcon from "./LoadingIcon.vue";
import { RepoSearch } from "../../wailsjs/go/main/App";

const modalStore = useModalStore();
const deploymentStore = useDeploymentStore();
const searchTerm = ref("");
const errorMessage = ref("");
const searchResults = ref<Repo[]>([]);
const isLoading = ref(false);

const searchFunction = debounce(searchRepos, 300);

function addRepo(repo: Repo) {
    deploymentStore.addRepo(repo);
    modalStore.deactiveModal();
}

function handleSearchInput() {
    if (searchTerm.value !== "") {
        searchFunction(searchTerm);
    }
}

async function searchRepos() {
    try {
        isLoading.value = true;
        const repos = await RepoSearch(searchTerm.value);
        isLoading.value = false;
        searchResults.value = repos;
    } catch (err) {
        const errMessage = typeof err === "string" ? err : "Unknown err...";
        errorMessage.value = errMessage;
    }
}

// TODO: move to helper/utility folder for sharing
function debounce<T extends Function>(callback: T, waitInMs: number) {
    let timeoutId: number | undefined;

    return function (this: ThisParameterType<T>, ...args: unknown[]) {
        const context = this;
        if (timeoutId) clearTimeout(timeoutId);

        timeoutId = setTimeout(() => {
            callback.apply(context, args);
        }, waitInMs);
    };
}
</script>

<template>
    <div>
        <h3 class="text-lg font-semibold text-gray-800 mb-3">
            Search for repo
        </h3>

        <div class="mb-4">
            <div v-if="errorMessage">Error: {{ errorMessage }}</div>
            <input
                type="text"
                v-model="searchTerm"
                @keyup="handleSearchInput"
                placeholder="Search..."
                class="w-full p-2 border border-gray-300 rounded-md focus:ring-indigo-500 focus:border-indigo-500 text-sm"
            />
            {{ isLoading }}
            <div v-if="isLoading" class="my-2">
                <LoadingIcon size="small" />
            </div>
            <div
                v-if="!isLoading && searchResults.length"
                id="autocomplete-dropdown"
                class="z-10 w-full mt-1 bg-white border border-gray-300 rounded-lg shadow-lg max-h-60 overflow-y-auto"
            >
                <ul class="py-1">
                    <li
                        v-for="searchResult in searchResults"
                        class="px-4 py-2 cursor-pointer hover:bg-gray-100"
                        @click="addRepo(searchResult)"
                    >
                        {{ searchResult.name }}
                    </li>
                </ul>
            </div>
        </div>

        <div class="flex justify-end space-x-2">
            <Button @click="modalStore.deactiveModal()" label="Cancel" />
        </div>
    </div>
</template>
