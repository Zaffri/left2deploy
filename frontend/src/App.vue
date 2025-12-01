<script lang="ts" setup>
import { onMounted, ref } from "vue";
import AppBar from "./components/AppBar.vue";
import Modal from "./components/Modal.vue";
import { useConfigStore } from "./stores/config";
import Setup from "./views/Setup.vue";
import LoadingIcon from "./components/LoadingIcon.vue";

const store = useConfigStore();
const isLoading = ref(true);

onMounted(async () => {
  await store.getGithubToken();

  if (store.githubToken) {
    isLoading.value = false
  }
});
</script>

<template>
  <AppBar />
  <Modal />

  <div v-if="store.error">
    <p class="mt-20 text-center">Failed to initiate app - please reload or check logs</p>
  </div>

  <div
    v-else-if="isLoading"
    class="flex justify-center items-center h-screen"
  >
    <LoadingIcon />
  </div>

  <div v-else class="flex flex-col items-center p-8 bg-gray-50 min-h-screen">
    <Setup v-if="!store.githubToken" />
    <router-view v-else />
  </div>
</template>

<style></style>
