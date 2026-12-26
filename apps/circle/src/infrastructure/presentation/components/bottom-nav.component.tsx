import { Flower, Trophy, User } from "@phosphor-icons/react";
import { NavLink } from "react-router";

const tabs = [
  { to: "/home", label: "Сад", icon: Flower },
  { to: "/leaderboard", label: "Рейтинг", icon: Trophy },
  { to: "/profile", label: "Профиль", icon: User },
];

export function BottomNav() {
  return (
    <nav className="app-bottom-nav" aria-label="Основная навигация">
      {tabs.map((tab) => {
        const Icon = tab.icon;
        return (
          <NavLink
            key={tab.to}
            to={tab.to}
            className={({ isActive }) =>
              `app-bottom-nav-tab${isActive ? " app-bottom-nav-tab--active" : ""}`
            }
          >
            {({ isActive }) => (
              <>
                <Icon weight={isActive ? "fill" : "regular"} aria-hidden="true" />
                <span>{tab.label}</span>
              </>
            )}
          </NavLink>
        );
      })}
    </nav>
  );
}
