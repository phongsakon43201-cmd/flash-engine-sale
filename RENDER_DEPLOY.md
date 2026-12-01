# Render portfolio demo

This project can run as one Render Free web service. Set `RUN_SQS_WORKER=true` to start the HTTP API and SQS consumer in the same Go process. Render Free services can sleep while idle, so messages may wait in SQS until a visitor wakes the service. This setup is for a portfolio demo, not production traffic or latency guarantees.

## Deploy the Blueprint

1. Push this repository, including `render.yaml`, to GitHub.
2. Open [New Blueprint](https://dashboard.render.com/blueprint/new?repo=https%3A%2F%2Fgithub.com%2Fphongsakon43201-cmd%2Fflash-engine-sale) and connect the repository.
3. Review the service and confirm its compute plan is `free` before applying it.
4. Set the required environment variables and upload the Firebase service-account JSON as a Render secret file at `/etc/secrets/firebase-service-account.json`.
5. Deploy, open `/health`, and test an order using a Firebase ID token for the demo Firebase project.

## Required variables and secret file

`render.yaml` prompts for these values with `sync: false`:

- `MONGO_URI`: URI for an isolated demo database on a MongoDB replica set. Use a separate database; do not point the demo at production records.
- `REDIS_URL`: Redis URL for the demo cache. Use `rediss://` when the provider requires TLS.
- `AWS_REGION`: Region containing the demo SQS queue and S3 bucket.
- `AWS_ACCESS_KEY_ID` and `AWS_SECRET_ACCESS_KEY`: credentials restricted to the demo queue and bucket. Do not use root account keys.
- `AWS_SQS_QUEUE_URL`: URL of the demo SQS queue.
- `AWS_S3_BUCKET`: name of the demo image bucket.

Upload the Firebase service-account JSON as a Render secret file with the exact path configured by `FIREBASE_CREDENTIALS_PATH`. Never commit the JSON or paste it into chat.

The service also sets `ENV=production`, `FIREBASE_DEV_MODE=false`, `RUN_SQS_WORKER=true`, and the demo database name. Do not change development authentication to `true` for a public service.

## Cost and limitations

The Render service is configured for the Free plan. MongoDB Atlas, Redis/Valkey, AWS, and Firebase are separate providers; their quotas, bandwidth, storage, and request limits still apply. A free-tier label does not guarantee a zero bill if a quota is exceeded or billing is enabled. Check each provider's usage and billing controls before sharing the demo.

## Verify the demo

- `GET /health` returns HTTP 200 after the service wakes.
- Public product routes can read the demo catalog.
- Protected endpoints reject requests without a valid Firebase token.
- A demo order is accepted, appears in SQS, and is processed into the demo MongoDB database.
- After idle sleep, expect the first request to take longer and queued orders to wait until the service wakes.
