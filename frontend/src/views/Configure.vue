<script setup lang="ts">
import { ref } from 'vue';
import Button from '../components/Button.vue';
import ManageToken from '../components/ManageToken.vue';
import router from '../router';

const currentTabSelection = ref<keyof typeof tabComponents>('manageToken');
const tabComponents = {
  manageToken: ManageToken
};
</script>

<template>
  <div class="flex items-center w-full mt-4">
    <!-- TODO: hide till other tabs introduced
    <div class="flex p-4 bg-gray-50 rounded-xl shadow-lg">
      <nav
        class="p-1 bg-white rounded-lg shadow-inner"
        aria-label="configuration tabs"
      >
        <Button
          label="Manage Token"
          type="primary"
        />
        <Button
          label="Variables"
          type="secondary"
        />
        <Button
          label="Commit fields"
          type="secondary"
        />
      </nav>
    </div> -->

    <div class="ml-auto">
      <Button
        label="Go back"
        type="primary"
        @click="router.push({ name: 'Deployment' })"
      />
    </div>
  </div>

  <div class="w-full mt-4 bg-white p-6 rounded-lg shadow-xl">
    <component :is="tabComponents[currentTabSelection]" />
  </div>
</template>
