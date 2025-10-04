"use client";

import { useSession } from "@/lib/auth-client";

export default function Dashboard() {
  // ✅ Call the hook at the top level
  const session = useSession();

  return <a>Dashboard {session.data?.user.email ?? "Not logged in"}</a>;
}
