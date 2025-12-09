<script setup lang="ts">
import { ref } from 'vue';
import { useConfigStore } from '../stores/config';
import Info from './Info.vue';
import Button from './Button.vue';
import router from '../router';

const configStore = useConfigStore();
const githubToken = ref('');

function setGithubToken() {
  configStore.setGithubToken(githubToken.value);
  githubToken.value = '';
  router.push({ name: 'Deployment' });
}

function clearGithubToken() {
  githubToken.value = '';
  configStore.setGithubToken('');
  router.push({ name: 'Setup' });
}
</script>

<template>
  <Info text="You already have a github token setup. Feel free to modify or clear it here." />

  <div v-if="configStore.error">
    {{ configStore.error }}
  </div>

  <div class="flex space-x-4">
    <input
      v-model="githubToken"
      type="password"
      placeholder="Your token..."
      class="grow appearance-none rounded-md border border-gray-300 px-4 py-2 text-base text-gray-700 placeholder-gray-500 focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:border-transparent transition duration-150 ease-in-out"
      aria-label="Access Token"
    >
  
    <Button
      label="Update"
      type="primary"
      @click="setGithubToken"
    />

    <Button
      label="Clear"
      type="secondary"
      @click="clearGithubToken"
    />
  </div>
</template>