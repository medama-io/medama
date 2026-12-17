import type { Config } from '@react-router/dev/config';

export default {
	ssr: false,
	// Scan route imports before serving the first page to avoid a mid-hydration reload.
	future: { unstable_optimizeDeps: true },
} satisfies Config;
