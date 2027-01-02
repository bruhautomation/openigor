# Panels

A panel is the pages of buttons, sliders and cameras for a room. It is a text, `panel.yaml`. Igor Hub keeps the panels and
gives them to the screens, so they are not put on a device with `igor.py`.

**The format** is in [guide.md](../../../internal/panel/guide.md), from "The layout" on: every kind of part and what it takes.

1. Ask which room, and for the names of its things in Home Assistant (`light.kitchen_table`). The person finds them in Home Assistant under
   **Settings › Devices & services › Entities**. Never guess them.
2. Begin with one from the gallery: `igor.py new panel my-kitchen --from movie-night`.
3. Write it, and look at each page:

   ```
   igor.py picture my-kitchen --page 1 -o /tmp/page1.png
   ```

   This needs Go. All lights, rooms and values on the picture are made up, whatever the names are. Without Go, the app shows it in the next step,
   before it is saved.
4. The person opens **Igor › Panels**, selects a panel or makes a new one, selects **Edit as text**, puts the text in and looks at it. Then
   **Save**. The screens change within seconds, and the app can undo it.

**To share one**, give its things names that anybody understands, such as `light.ceiling`, and list them in a comment at the top, so that the next person knows
what to change. Take the picture with Go as above. One from Igor Hub shows your own home.
