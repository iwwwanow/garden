import { NavLink } from "react-router";

const tabs = [
  { to: "/home", label: "Сад", icon: "✿" },
  { to: "/leaderboard", label: "Рейтинг", icon: "▲" },
  { to: "/profile", label: "Профиль", icon: "●" },
];

export function BottomNav() {
  return (
    <nav
      className="fixed inset-x-0 bottom-0 z-30 grid h-[101px] grid-cols-3 border-t border-kumo-line bg-kumo-recessed"
      aria-label="Основная навигация"
    >
      {tabs.map((tab) => (
        <NavLink
          key={tab.to}
          to={tab.to}
          className={({ isActive }) =>
            `flex flex-col items-center justify-center gap-1 text-base transition-colors ${
              isActive
                ? "bg-kumo-tint font-semibold text-kumo-brand"
                : "text-kumo-default hover:bg-kumo-tint"
            }`
          }
        >
          <span className="text-2xl leading-none" aria-hidden="true">{tab.icon}</span>
          <span>{tab.label}</span>
        </NavLink>
      ))}
    </nav>
  );
}
