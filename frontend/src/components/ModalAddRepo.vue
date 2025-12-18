<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useDeploymentStore, type Repo } from "../stores/deployment";
import { useModalStore } from "../stores/modal";
import Button from "./Button.vue";
import LoadingIcon from "./LoadingIcon.vue";

const modalStore = useModalStore();
const deploymentStore = useDeploymentStore();
const searchInputRef = ref<HTMLInputElement | null>(null);
const searchTerm = ref("");
const errorMessage = ref("");
const searchResults = ref<Repo[]>([]);
const isLoading = ref(false);

const searchFunction = debounce(searchRepos, 300);

function addRepos(repos: Repo[]) {
  deploymentStore.addRepos(repos);
  modalStore.deactiveModal();
}

function handleSearchInput() {
  if (searchTerm.value !== "") {
    searchFunction(searchTerm);
  }
}

async function searchRepos() {
  errorMessage.value = '';
  isLoading.value = true;

  const repos = await deploymentStore.repoSearch(searchTerm.value);
  isLoading.value = false;
  
  if ('error' in repos && repos.error) {
    errorMessage.value = repos.error;
  } else {
    searchResults.value = repos.results ?? [];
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

const selectedRepos = computed(() => {
  return searchResults.value.filter(searchResult => searchResult.selected);
});

onMounted(() => {
  if (searchInputRef.value) {
    searchInputRef.value.focus();
  }
});
</script>

<template>
  <div>
    <h3 class="text-lg font-semibold text-gray-800 mb-3">
      Search for repo
    </h3>

    <div class="mb-4">
      <div v-if="errorMessage">
        Error: {{ errorMessage }}
      </div>

      <input
        ref="searchInputRef"
        v-model="searchTerm"
        type="text"
        placeholder="Search..."
        class="w-full p-2 border border-gray-300 rounded-md focus:ring-indigo-500 focus:border-indigo-500 text-sm"
        @keyup="handleSearchInput"
      >

      <div
        v-if="isLoading"
        class="my-2"
      >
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
            :key="searchResult.name"
            class="cursor-pointer hover:bg-gray-100"
          >
            <label class="px-4 py-2 flex items-center cursor-pointer space-x-3">
              <input
                v-model="searchResult.selected"
                type="checkbox"
                class="peer sr-only"
              >
              
              <div class="h-4 w-4 rounded border-2 border-gray-300 bg-white transition-colors peer-checked:border-blue-600 peer-checked:bg-blue-600" />
              
              <svg
                class="h-3 w-3 text-white opacity-0 transition-opacity peer-checked:opacity-100"
                fill="none"
                stroke="currentColor"
                viewBox="0 0 24 24"
              >
                <path
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  stroke-width="3"
                  d="M5 13l4 4L19 7"
                />
              </svg>

              {{ searchResult.name }}
            </label>
          </li>
        </ul>
      </div>
    </div>

    <div class="flex justify-end space-x-2">
      <Button
        type="primary"
        label="Confirm"
        @click="addRepos(selectedRepos)"
      />

      <Button
        label="Cancel"
        @click="modalStore.deactiveModal()"
      />
    </div>
  </div>
</template>
