import { web } from "@iwwwanow/eslint-config/web";

export default [
  {
    ignores: ["src/infrastructure/generated/**"],
  },
  ...web({
    root: import.meta.dirname,
    applicationPackages: ["zod"],
    aliases: ["circle/*"],
    namingOverrides: {
      "src/infrastructure/presentation/components/**": "@(index|*.component|*.component.svelte)",
    },
  }),
];
