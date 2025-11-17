import { defineStore } from "pinia";

const state = (): {
  active: boolean;
  componentName: AvailableComponents | null;
} => ({
  active: false,
  componentName: null,
});

type AvailableComponents = "ModalAddRepo";

export const useModalStore = defineStore("modal", {
  state,
  actions: {
    activateModal(componentName: AvailableComponents) {
      this.active = true;
      this.componentName = componentName;
    },
    deactiveModal() {
      this.active = false;
      this.componentName = null;
    },
  },
});
