import { web } from "@iwwwanow/eslint-config/web";

export default [
  ...web({
    root: import.meta.dirname,
    aliases: ["circle/*"],
    namingOverrides: {
      "src/infrastructure/presentation/components/**": "@(index|*.component|*.component.svelte)",
    },
  }),
];
