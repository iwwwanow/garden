import { composeApp } from "../composition";
import { loadConfig } from "../config";
import { mountApp } from "./app.entrypoint";

const config = loadConfig();
const app = composeApp(config);
const target = document.getElementById("app");
if (!target) throw new Error("Root element #app is missing");
mountApp(app.presentation, target);
