import { createTheme } from "@mui/material/styles";

export const theme = createTheme({
  palette: {
    mode: "dark",
    background: {
      default: "#0d1117",
      paper: "#161b22",
    },
    text: {
      primary: "#c9d1d9",
      secondary: "#8b949e",
    },
    primary: {
      main: "#2f81f7", // GitHub blue
    },
    success: {
      main: "#238636", // GitHub green action button
    },
    divider: "#30363d",
  },
  typography: {
    fontFamily: [
      `-apple-system`,
      `BlinkMacSystemFont`,
      `"Segoe UI"`,
      `"Noto Sans"`,
      `"Helvetica Neue"`,
      `Arial`,
      `sans-serif`,
    ].join(","),
    mono: [
      `"SFMono-Regular"`,
      `"Consolas"`,
      `"Liberation Mono"`,
      `"Menlo"`,
      `monospace`,
    ].join(","),
  },
});
