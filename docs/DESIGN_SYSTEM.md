# Ryevo design system

## Brand and voice

**Ryevo** · *One room. Endless play.* Use a text wordmark until original brand artwork is available. The interface prioritizes the room and the current decision. Put the invitation and role near the roster, the current turn and input near the board, and connection feedback near the action it affects. Use short labels such as “Copy invite”, “Ready”, and “Back to lobby”. Use original or appropriately licensed artwork, with provenance recorded before shipping. Game boards share Ryevo's typography and components while retaining familiar rules and visual cues.

## Foundation tokens

- **Brand.** Primary `#818CF8`, accent `#2DD4BF`, and dark canvas `#11121C`. Use theme-specific text colors for contrast and reserve the accent for the connected service indicator.
- **Light.** Canvas `#F5F6FC`, surface `#FFFFFF`, primary text `#1D223A`, secondary text `#484F70`, and deep indigo for accent text.
- **Dark.** Canvas `#11121C`, surface `#191B2A`, primary text `#F4F5FF`, and secondary text `#B1B4CC`.
- **Typography.** Use a native system sans-serif stack for UI, regular and semibold weights, 16 px body default, and tabular numerals for codes and scoreboards. Use readable letter spacing for invitations and mixed-case button labels. Preserve browser zoom and user font settings.
- **Spacing and shape.** Use a 4 px spacing unit, with 8, 12, 16, 24, and 32 px group spacing as defaults. Use clear surface boundaries, a visible focus outline with offset, and a consistent corner radius. Reserve animations for state changes with a reduced-motion equivalent.
- **Theme preference.** The preview starts in dark theme and remembers an explicit light or dark choice in the browser. Theme settings are independent of guest identity and game state.

Map semantic tokens to Tailwind so game modules inherit both themes. Verify contrast for the actual pairs, including disabled and focus treatments, when components are implemented. Do not use theme hue alone to represent roles, moves, or outcomes.

## Layout and components

The foundation dashboard contains a responsive navigation shell, a platform hero, a planned game catalog and live connection status. Create Room and Join Room are disabled with an availability explanation. The controller and game illustrations are original SVGs authored for the dashboard. The room layouts below remain planned.

- **Entry.** Show Create room and Join room as the main choices. An invitation opens the join form with the invitation already applied. Label code and nickname fields, keep valid entries after recoverable errors, and provide editable seat preference.
- **Lobby.** Show host and participation roles, roster and ready status, game selection, invite controls, and eligibility guidance for Start. Move less common host actions into a labeled menu. A start button explains missing seats or readiness when unavailable.
- **Game view.** On narrow screens, prioritize the phase or turn, board or question, then roster and host controls. On wider screens, add a roster and controls panel beside the main game area. Use one column by default and consider a two-column layout around 768 CSS px where the board and text fit. Verify at 320 CSS px and keep all required actions reachable in both orientations. Lazy-load the game view and keep the shared room header available while loading.
- **Controls.** Standardize buttons, field errors, copy feedback, role badges with text, readiness toggles, confirmation dialogs, game boards, a Trivia answer group, and scoreboard. A spectator sees a clear role indicator and readable state without actionable player controls. Spectate & Host retains the host controls. Destructive session commands such as ending a match require explicit confirmation.
- **Status and results.** Distinguish loading, resynchronizing, disconnected, room unavailable, and final outcome. Disable stale input until a current snapshot arrives. Announce when play can resume and provide a recovery action when automatic retries stop. Show result and Back to lobby when authorized, keeping a link back to entry when the room expires.

## Accessibility

Target WCAG 2.2 AA pending PRD D-08. Use native labeled controls, useful focus order and restoration, and keyboard access to all moves and hosting. Announce important changes in a status region. Keep timers readable without announcing every tick. Test the approved room-wide Trivia timing accommodation before launch. Represent board pieces with distinct marks or text in addition to color. Size touch targets for use on the smallest approved screen and verify text zoom, increased text spacing, reduced motion, theme contrast, and keyboard and screen-reader play. [W3C WCAG 2.2](https://www.w3.org/TR/WCAG22/)

The library uses X and O or distinct Jade and Coral disc shapes for the boards. The shared match layout and scoreboard inherit theme tokens. Trivia uses labeled choices, an answer lock status, and a time warning at five seconds or less. CSS honors reduced motion and sound requires an enabled preference and browser interaction. [Gameplay](GAMEPLAY.md)
