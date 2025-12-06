<script setup lang="ts">
import { ref } from "vue";
import Info from "../components/Info.vue";
import { useConfigStore } from "../stores/config";
import router from "../router";

const store = useConfigStore();
const githubToken = ref("");

function setGithubToken() {
  store.setGithubToken(githubToken.value);
  router.push({ name: 'Deployment' });
}
</script>

<template>
  <div class="w-full max-w-md mt-10 bg-white p-6 rounded-lg shadow-xl">
    <h2 class="text-xl font-semibold text-gray-800 mb-4">
      Enter your GitHub token
    </h2>

    <Info
      text="Note: the GitHub token will be stored safely in your operating systems credential manager."
    />

    <div class="flex space-x-3">
      <input
        v-model="githubToken"
        type="password"
        placeholder="Your token..."
        class="grow appearance-none rounded-md border border-gray-300 px-4 py-2 text-base text-gray-700 placeholder-gray-500 focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:border-transparent transition duration-150 ease-in-out"
        aria-label="Access Token"
      >

      <button
        type="submit"
        class="inline-flex items-center justify-center rounded-md border border-transparent bg-indigo-500 px-4 py-2 text-base font-medium text-white shadow-sm hover:bg-indigo-700 focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:ring-offset-2 transition duration-150 ease-in-out"
        @click="setGithubToken"
      >
        Start
      </button>
    </div>
  </div>
</template>
