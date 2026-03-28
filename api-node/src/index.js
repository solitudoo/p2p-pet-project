const express = require('express');

const app = express();
const port = Number(process.env.PORT || 8080);

app.use(express.json());

const sessions = [];

app.get('/health', (_req, res) => {
  res.json({ status: 'ok', service: 'api-node' });
});

app.get('/v1/sessions', (_req, res) => {
  res.json(sessions);
});

app.post('/v1/sessions', (req, res) => {
  const { coin, wallet, workersRequired, pricePerWorkerUsd, durationHours } = req.body || {};

  if (!coin || !wallet || !workersRequired || !pricePerWorkerUsd || !durationHours) {
    return res.status(400).json({ error: 'coin, wallet, workersRequired, pricePerWorkerUsd, durationHours are required' });
  }

  const session = {
    id: `sess-${Date.now()}`,
    coin,
    wallet,
    workersRequired: Number(workersRequired),
    pricePerWorkerUsd: Number(pricePerWorkerUsd),
    durationHours: Number(durationHours),
    createdAt: new Date().toISOString()
  };

  sessions.push(session);
  return res.status(201).json(session);
});

app.listen(port, () => {
  // eslint-disable-next-line no-console
  console.log(`api-node listening on :${port}`);
});
