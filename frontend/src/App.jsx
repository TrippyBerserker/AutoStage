import { useState } from "react";
import {
  Box,
  Container,
  TextField,
  Button,
  Typography,
  Paper,
  Divider,
} from "@mui/material";

function App() {
  const [repo, setRepo] = useState("");
  const [stacks, setStacks] = useState([]);       // NEW multiple stacks
  const [selectedStack, setSelectedStack] = useState(""); // NEW selected stack
  const [dockerfile, setDockerfile] = useState("");
  const [workflow, setWorkflow] = useState("");

  const analyzeRepo = async () => {
    const res = await fetch("http://localhost:8080/analyze", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ repo }),
    });

    const data = await res.json();
    setStacks(data.stacks || []);

    if (data.stacks && data.stacks.length > 0) {
      setSelectedStack(data.stacks[0].name); // default = highest scoring
    }
  };

  const generateFiles = async () => {
    const res = await fetch("http://localhost:8080/generate", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ stack: selectedStack }),
    });

    const data = await res.json();
    setDockerfile(data.dockerfile);
    setWorkflow(data.github_workflow);
  };

  return (
    <Container maxWidth="md" sx={{ mt: 6 }}>
      <Typography variant="h4" sx={{ mb: 4, fontWeight: 600 }}>
        AutoStage
      </Typography>

      <Paper sx={{ p: 3, backgroundColor: "background.paper" }} elevation={3}>
        <TextField
          label="GitHub Repo URL"
          variant="outlined"
          fullWidth
          value={repo}
          onChange={(e) => setRepo(e.target.value)}
          sx={{ mb: 2 }}
        />

        <Button variant="contained" color="primary" onClick={analyzeRepo}>
          Analyze
        </Button>

        {stacks.length > 0 && (
          <Box sx={{ mt: 3 }}>
            <Typography sx={{ mb: 1 }}>Detected stacks:</Typography>

            {stacks.map((s) => (
              <Button
                key={s.name}
                sx={{ mr: 1, mb: 1 }}
                variant={selectedStack === s.name ? "contained" : "outlined"}
                onClick={() => setSelectedStack(s.name)}
              >
                {s.name} ({s.percent}%)
              </Button>
            ))}

            <Box sx={{ mt: 2 }}>
              <Button variant="contained" color="success" onClick={generateFiles}>
                Generate Files
              </Button>
            </Box>
          </Box>
        )}
      </Paper>

      {dockerfile && (
        <Paper sx={{ p: 3, mt: 4, whiteSpace: "pre-wrap" }}>
          <Typography variant="h6">Dockerfile</Typography>
          <Divider sx={{ my: 2 }} />
          <Typography fontFamily="mono">{dockerfile}</Typography>
        </Paper>
      )}

      {workflow && (
        <Paper sx={{ p: 3, mt: 4, whiteSpace: "pre-wrap" }}>
          <Typography variant="h6">GitHub Workflow</Typography>
          <Divider sx={{ my: 2 }} />
          <Typography fontFamily="mono">{workflow}</Typography>
        </Paper>
      )}
    </Container>
  );
}

export default App;
