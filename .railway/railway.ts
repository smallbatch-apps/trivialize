import { defineRailway, github, postgres, preserve, project, service, volume } from "railway/iac";

const REPO = "smallbatch-apps/trivialize";

export default defineRailway(() => {
  const db = postgres("postgres");

  const backend = service("backend", {
    source: github(REPO, { branch: "main", rootDirectory: "/backend" }),
    build: { builder: "DOCKERFILE", watchPatterns: ["/backend/**"] },
    preDeploy: "/app/migrate",
    healthcheck: "/api/health",
    env: {
      PORT: "8080",
      DATABASE_DSN: db.env.DATABASE_URL,
      UPLOAD_DIR: "/data",
      JWT_SECRET: preserve(),
      TRIVIALIZE_COMPANY_ID: preserve(),
      ADMIN_USER: preserve(),
      ADMIN_PASS: preserve(),
    },
    volumeMounts: {
      "/data": volume("uploads", { region: "asia-southeast1-eqsg3a", sizeMB: 5000 }),
    },
  });

  const frontend = service("frontend", {
    source: github(REPO, { branch: "main", rootDirectory: "/frontend" }),
    build: { builder: "RAILPACK", watchPatterns: ["/frontend/**"] },
    start: "npm start",
    healthcheck: "/login",
    env: {
      GO_BACKEND_URL: "http://${{backend.RAILWAY_PRIVATE_DOMAIN}}:${{backend.PORT}}",
      BODY_SIZE_LIMIT: "16M",
    },
  });

  return project("trivialize", {
    resources: [db, backend, frontend],
  });
});
