import prisma from "@qm-nav-site/db";
import { TRPCError } from "@trpc/server";
import z from "zod";

import { publicProcedure, router } from "../index";

export const todoRouter = router({
	create: publicProcedure.input(z.object({ text: z.string().min(1) })).mutation(
		async ({ input }) =>
			await prisma.todo.create({
				data: {
					text: input.text,
				},
			})
	),

	delete: publicProcedure
		.input(z.object({ id: z.number() }))
		.mutation(async ({ input }) => {
			try {
				return await prisma.todo.delete({
					where: { id: input.id },
				});
			} catch (error) {
				throw new TRPCError({
					code: "NOT_FOUND",
					message: "Todo not found",
				});
			}
		}),
	getAll: publicProcedure.query(
		async () =>
			await prisma.todo.findMany({
				orderBy: {
					id: "asc",
				},
			})
	),

	toggle: publicProcedure
		.input(z.object({ completed: z.boolean(), id: z.number() }))
		.mutation(async ({ input }) => {
			try {
				return await prisma.todo.update({
					data: { completed: input.completed },
					where: { id: input.id },
				});
			} catch (error) {
				throw new TRPCError({
					code: "NOT_FOUND",
					message: "Todo not found",
				});
			}
		}),
});
