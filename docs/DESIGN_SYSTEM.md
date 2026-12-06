# Ryevo design system

## Brand and voice

**Ryevo** · *One room. Endless play.* Use a text wordmark until original brand artwork is available. The interface prioritizes the room and the current decision. Put the invitation and role near the roster, the current turn and input near the board, and connection feedback near the action it affects. Use short labels such as “Copy invite”, “Ready”, and “Back to lobby”. Use original or appropriately licensed artwork, with provenance recorded before shipping. Game boards share Ryevo's typography and components while retaining familiar rules and visual cues.

## Proposed tokens

- **Light.** Canvas `#F6F8FC`, surface `#FFFFFF`, primary text `#14223A`, secondary text `#43546D`, control border `#667A95`, accent `#254BC7`, text on accent `#FFFFFF`.
- **Dark.** Canvas `#101722`, surface `#192536`, primary text `#F0F5FF`, secondary text `#B4C5DE`, control border `#7C92B2`, accent `#ACC0FF`, text on accent `#121F45`.
- **Typography.** Use a native system sans-serif stack for UI, regular and semibold weights, 16 px body default, and tabular numerals for codes and scoreboards. Use readable letter spacing for invitations and mixed-case button labels. Preserve browser zoom and user font settings.
- **Spacing and shape.** Use a 4 px spacing unit, with 8, 12, 16, 24, and 32 px group spacing as defaults. Use clear surface boundaries, a visible focus outline with offset, and a consistent corner radius. Reserve animations for state changes with a reduced-motion equivalent.
- **Theme preference.** Start with the device preference. Offer explicit light and dark selections and persist the choice locally. Theme settings have no effect on match authority or guest credentials.

Map semantic tokens to Tailwind so game modules inherit both themes. Verify contrast for the actual pairs, including disabled and focus treatments, when components are implemented. Do not use theme hue alone to represent roles, moves, or outcomes.

## Layout and components

- **Entry.** Show Create room and Join room as the main choices. An invitation opens the join form with the invitation already applied. Label code and nickname fields, keep valid entries after recoverable errors, and provide editable seat preference.
- **Lobby.** Show host and participation roles, roster and ready status, game selection, invite controls, and eligibility guidance for Start. Move less common host actions into a labeled menu. A start button explains missing seats or readiness when unavailable.
- **Game view.** On narrow screens, prioritize the phase or turn, board or question, then roster and host controls. On wider screens, add a roster and controls panel beside the main game area. Use one column by default and consider a two-column layout around 768 CSS px where the board and text fit. Verify at 320 CSS px and keep all required actions reachable in both orientations. Lazy-load the game view and keep the shared room header available while loading.
- **Controls.** Standardize buttons, field errors, copy feedback, role badges with text, readiness toggles, confirmation dialogs, game boards, a Trivia answer group, and scoreboard. A spectator sees a clear role indicator and readable state without actionable player controls. Spectate & Host retains the host controls. Destructive session commands such as ending a match require explicit confirmation.
- **Status and results.** Distinguish loading, resynchronizing, disconnected, room unavailable, and final outcome. Disable stale input until a current snapshot arrives. Announce when play can resume and provide a recovery action when automatic retries stop. Show result and Back to lobby when authorized, keeping a link back to entry when the room expires.

## Accessibility

Target WCAG 2.2 AA pending PRD D-08. Use native labeled controls, useful focus order and restoration, and keyboard access to all moves and hosting. Announce important changes in a status region. Keep timers readable without announcing every tick. Test the approved room-wide Trivia timing accommodation before launch. Represent board pieces with distinct marks or text in addition to color. Size touch targets for use on the smallest approved screen and verify text zoom, increased text spacing, reduced motion, theme contrast, and keyboard and screen-reader play. [W3C WCAG 2.2](https://www.w3.org/TR/WCAG22/)
