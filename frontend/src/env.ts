import { defineEnvVars } from '@sveltejs/kit/env';
import { building } from '$app/env';

export const variables = defineEnvVars({
  GO_BACKEND_URL: {
    description: 'Base URL of the Go backend, e.g. http://localhost:8080',
    schema: (value) => {
      if (value) return value.replace(/\/$/, '');
      if (building) return '';
      throw new Error('GO_BACKEND_URL is required');
    }
  }
});
