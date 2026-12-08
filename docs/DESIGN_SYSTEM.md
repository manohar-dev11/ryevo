# Ryevo design system

## Brand and voice

**Ryevo** · *One room. Endless play.* The original R mark serves as both the favicon and the brand mark beside the Ryevo wordmark. The illustration family uses simple game pieces, clear silhouettes, and flat ink, indigo, and teal. Keep invitations and roles near the roster, the current turn and input near the board, and connection feedback near the affected action. Use short labels such as “Copy room code”, “Mark ready”, and “Return to lobby”. [Artwork provenance](GAMEPLAY.md#question-bank-and-artwork)

## Foundation tokens

- **Brand.** Primary `#818CF8`, accent `#2DD4BF`, and dark canvas `#11121C`. Use indigo for primary actions and teal for connected, ready, or correct states paired with text.
- **Light.** Canvas `#F5F6FC`, surface `#FFFFFF`, primary text `#1D223A`, secondary text `#4D5470`, and deep indigo for accent text.
- **Dark.** Canvas `#11121C`, surface `#191B2A`, primary text `#F4F5FF`, and secondary text `#B7BAD1`.
- **Typography.** Use a native system sans-serif stack for UI, regular and semibold weights, 16 px body default, and tabular numerals for codes and scoreboards. Use readable letter spacing for invitations and mixed-case button labels. Preserve browser zoom and user font settings.
- **Spacing and shape.** Use a 4 px spacing unit, with 8, 12, 16, 24, and 32 px group spacing as defaults. Use clear surface boundaries, a visible focus outline with offset, and a consistent corner radius. Reserve animations for state changes with a reduced-motion equivalent.
- **Preferences.** Dark is the initial theme. Store theme, global game mute, and volume in browser-local preferences independent of guest identity. Unlock audio through normal interaction, use short original cues, and keep visual feedback available with mute on.

Map semantic tokens to Tailwind so game modules inherit both themes. Verify contrast for the actual pairs, including disabled and focus treatments, when components are implemented. Do not use theme hue alone to represent roles, moves, or outcomes.

## Layout and components

The dashboard uses a compact horizontal header, a private-room hero with two primary tasks, and a game grid with search and category filtering. The footer contains the service status and build. Use the application's shared fields, controls, focus ring, and status surfaces throughout discovery, entry, and play.

- **Entry.** Show Create room and Join room as the main choices. An invitation opens the join form with the invitation already applied. Label code and nickname fields, keep valid entries after recoverable errors, and provide editable seat preference.
- **Lobby.** Use initials, role labels, presence text, and explicit readiness status. Show the next roster and game options together. Place copy actions beside invitation fields. Guide the host toward the missing minimum seats or ready players and require confirmation before closing a room.
- **Game view.** On narrow screens, prioritize the phase or turn, board or question, then roster and host controls. On wider screens, add a roster and controls panel beside the main game area. Use one column by default and consider a two-column layout around 768 CSS px where the board and text fit. Verify at 320 CSS px and keep all required actions reachable in both orientations. Lazy-load the game view and keep the shared room header available while loading.
- **Controls.** Standardize buttons, field errors, copy feedback, role badges with text, readiness toggles, confirmation dialogs, game boards, a Trivia answer group, and scoreboard. A spectator sees a clear role indicator and readable state without actionable player controls. Spectate & Host retains the host controls. Destructive session commands such as ending a match require explicit confirmation.
- **Status and results.** Distinguish loading, resynchronizing, disconnected, room unavailable, and final outcome. Disable stale input until a current snapshot arrives. Announce when play can resume and provide a recovery action when automatic retries stop. Show result and Back to lobby when authorized, keeping a link back to entry when the room expires.

## Accessibility

Target WCAG 2.2 AA pending PRD D-08. Use native labeled controls, useful focus order and restoration, and keyboard access to all moves and hosting. Announce important changes in a status region. Keep timers readable without announcing every tick. Test the approved room-wide Trivia timing accommodation before launch. Represent board pieces with distinct marks or text in addition to color. Size touch targets for use on the smallest approved screen and verify text zoom, increased text spacing, reduced motion, theme contrast, and keyboard and screen-reader play. [W3C WCAG 2.2](https://www.w3.org/TR/WCAG22/)

The library uses X and O or distinct Jade and Coral disc symbols. Trivia labels the guest's locked answer and its result when revealed. Focus returns to the opening control after dismissing a room entry or game guide. Main controls target 44 CSS px in height. At narrow widths the seven drop columns keep their labels and use the width available in the board. Verify text contrast at 4.5:1 for the primary text pairs in both themes. Physical mobile keyboards and assistive technology remain part of the release matrix. [Gameplay](GAMEPLAY.md) · [Testing strategy](TESTING_STRATEGY.md)
