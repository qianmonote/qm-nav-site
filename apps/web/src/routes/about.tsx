import { useQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/about")({
	component: AboutComponent,
});

const GO_API = import.meta.env.VITE_GO_API_URL ?? "http://localhost:3001";

interface Profile {
	avatarUrl: string;
	bio: string;
	email: string;
	github: string;
	location: string;
	name: string;
	skills: string[];
	username: string;
}

function useProfile() {
	return useQuery<Profile>({
		queryFn: async () => {
			const res = await fetch(`${GO_API}/api/about`);
			if (!res.ok) {
				throw new Error("Failed to fetch profile");
			}
			return res.json();
		},
		queryKey: ["about"],
	});
}

function AboutComponent() {
	const { data, isLoading, isError } = useProfile();

	if (isLoading) {
		return (
			<div className="flex h-full items-center justify-center text-muted-foreground">
				Loading profile...
			</div>
		);
	}

	if (isError || !data) {
		return (
			<div className="flex h-full items-center justify-center text-destructive">
				Failed to load profile. Make sure the Go server is running on{" "}
				<code className="ml-1">{GO_API}</code>.
			</div>
		);
	}

	return (
		<div className="container mx-auto max-w-2xl px-4 py-8">
			<div className="rounded-xl border bg-card p-8 shadow-sm">
				<div className="mb-8 flex items-center gap-6">
					<img
						alt={`${data.name} avatar`}
						className="h-20 w-20 rounded-full border-2 border-border object-cover"
						onError={(e) => {
							(e.currentTarget as HTMLImageElement).src =
								`https://ui-avatars.com/api/?name=${encodeURIComponent(data.name)}&background=random`;
						}}
						src={data.avatarUrl}
					/>
					<div>
						<h1 className="font-bold text-2xl">{data.name}</h1>
						<p className="text-muted-foreground">@{data.username}</p>
						<p className="mt-1 text-muted-foreground text-sm">
							{data.location}
						</p>
					</div>
				</div>

				<p className="mb-8 text-muted-foreground leading-relaxed">{data.bio}</p>

				<section className="mb-6">
					<h2 className="mb-3 font-semibold text-muted-foreground text-sm uppercase tracking-widest">
						Skills
					</h2>
					<div className="flex flex-wrap gap-2">
						{data.skills.map((skill) => (
							<span
								className="rounded-full border px-3 py-1 font-medium text-sm"
								key={skill}
							>
								{skill}
							</span>
						))}
					</div>
				</section>

				<section>
					<h2 className="mb-3 font-semibold text-muted-foreground text-sm uppercase tracking-widest">
						Contact
					</h2>
					<div className="flex flex-col gap-2 text-sm">
						<a
							className="flex items-center gap-2 hover:underline"
							href={data.github}
							rel="noopener noreferrer"
							target="_blank"
						>
							<span className="text-muted-foreground">GitHub</span>
							<span>{data.github}</span>
						</a>
						<a
							className="flex items-center gap-2 hover:underline"
							href={`mailto:${data.email}`}
						>
							<span className="text-muted-foreground">Email</span>
							<span>{data.email}</span>
						</a>
					</div>
				</section>
			</div>

			<p className="mt-4 text-center text-muted-foreground text-xs">
				Powered by Go API · <code>GET {GO_API}/api/about</code>
			</p>
		</div>
	);
}
