import { NavLink } from "react-router";

const tabs = [
  { to: "/home", label: "Сад", icon: "✿" },
  { to: "/leaderboard", label: "Рейтинг", icon: "▲" },
  { to: "/profile", label: "Профиль", icon: "●" },
];

export function BottomNav() {
  return (
    <nav className="bottom-nav" aria-label="Основная навигация">
      {tabs.map((tab) => (
        <NavLink
          key={tab.to}
          to={tab.to}
          className={({ isActive }) =>
            `bottom-nav__item${isActive ? " bottom-nav__item--active" : ""}`
          }
        >
          <span className="bottom-nav__icon" aria-hidden="true">{tab.icon}</span>
          <span>{tab.label}</span>
        </NavLink>
      ))}
    </nav>
  );
}
