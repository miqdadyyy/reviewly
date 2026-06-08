import {Sparkles} from "lucide-react"
import {NavLink} from "react-router-dom"

import {cn} from "@/lib/utils"
import {navGroups} from "@/data/constants"

export function AppSidebar() {
    return (
        <aside className="border-r bg-sidebar px-4 py-4 text-sidebar-foreground">
            <div className="flex items-center gap-3 px-2 pb-4">
                <div
                    className="flex size-9 items-center justify-center rounded-lg bg-sidebar-primary text-sidebar-primary-foreground shadow-xs ring-1 ring-foreground/10">
                    <Sparkles className="size-5"/>
                </div>
                <div>
                    <p className="text-base font-semibold">Reviewly</p>
                    <p className="text-xs text-muted-foreground">AI-assisted PR review</p>
                </div>
            </div>

            {navGroups.map((group) => (
                <div key={group.title} className="mt-6">
                    <p className="mb-2 px-2 text-[11px] font-medium tracking-[0.18em] text-muted-foreground uppercase">
                        {group.title}
                    </p>
                    <div className="space-y-1">
                        {group.items
                            .filter((item) => !item.hidden)
                            .map((item) => (
                                <NavLink
                                    key={item.screen}
                                    to={item.path}
                                    end={item.path === "/"}
                                    className={({isActive}) =>
                                        cn(
                                            "flex h-9 w-full items-center justify-start gap-3 rounded-lg px-3 text-sm",
                                            isActive
                                                ? "bg-sidebar-accent font-medium text-sidebar-foreground ring-1 ring-foreground/10"
                                                : "text-muted-foreground hover:bg-sidebar-accent/70 hover:text-sidebar-foreground"
                                        )
                                    }
                                >
                                    <item.icon className="size-4"/>
                                    <span>{item.label}</span>
                                </NavLink>
                            ))}
                    </div>
                </div>
            ))}
        </aside>
    )
}
