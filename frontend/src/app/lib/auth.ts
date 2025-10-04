import { account, user, session, verification } from "@/db/schema";
import { db } from "@/index";
import { betterAuth } from "better-auth";
import { drizzleAdapter } from "better-auth/adapters/drizzle";
import { organizationClient } from "better-auth/client/plugins";
import { organization } from "better-auth/plugins";

export const auth = betterAuth({
    database: drizzleAdapter(db, {
        provider: "pg",
        schema: {
            user,
            account,
            session,
            verification
        }
    }),
    emailAndPassword: {
        enabled: true,
    },
    session: {
        expiresIn: 7 * 24 * 60 * 60,
    },
    plugins: [ 
        organization(),
        organizationClient()
    ] 
});