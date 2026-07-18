import { createFileRoute, Outlet, redirect } from "@tanstack/react-router";

import { authClient } from "@/lib/auth-client";

export const Route = createFileRoute("/_auth")({
	beforeLoad: async () => {
		let session: Awaited<ReturnType<typeof authClient.getSession>>;
		try {
			session = await authClient.getSession();
		} catch {
			throw redirect({ to: "/login" });
		}
		if (!session.data) {
			throw redirect({ to: "/login" });
		}
		return { session };
	},
	component: AuthLayout,
});

function AuthLayout() {
	return <Outlet />;
}
