# What's what

Igor comes in pieces. Each has its own name, and you need only some of them.

| Name | What it is | Where it runs |
|---|---|---|
| **Igor Hub** | The app that adds, sets up and updates your devices, and holds your panels | In Home Assistant |
| **Igor** | What you see and talk to: voice, screen, panels, intercom | On each device |
| **Igor OS** | The system under Igor. It starts the device, joins the Wi-Fi and runs Igor. There is one for each model | On each Echo, tablet or display that Igor was installed on |
| **Igor for Android**, **Igor for iPad and iPhone** | Igor as an app, on a device that keeps its own system | On the tablet or phone |

```mermaid
flowchart TB
  subgraph ha["Home Assistant"]
    hub["<b>Igor Hub</b><br>adds, sets up and updates"]
  end
  subgraph echo["Echo, tablet or display"]
    igor["<b>Igor</b><br>voice, screen, intercom"] --- os["<b>Igor OS</b><br>starts the device, Wi-Fi"]
  end
  subgraph pe["Voice Preview Edition"]
    one["<b>Igor</b><br>with its system in one piece"]
  end
  subgraph ipad["iPad, iPhone or Android tablet"]
    app["<b>Igor for Android</b> or<br><b>Igor for iPad and iPhone</b>"] --- own["Apple's or Google's system"]
  end
  hub --- echo
  hub --- pe
  hub -- "settings and panels, no updates" --- ipad
```

## The numbers

There are two, for example **Igor 0.9.20** and **Igor OS 1**.

- **The release**, such as 0.9.20. Igor Hub, Igor and the apps for Android, iPad and iPhone are different programs, but they come from one project and are
  released together, so they share this number. Igor Hub 0.9.20 brings your devices Igor 0.9.20.
- **Igor OS**, such as 1, 2 or 3. It goes up only when Igor OS itself changes, which is seldom. Every model counts the same way: Igor OS 2 means the same changes on
  an Echo and on a tablet.

An Igor OS from before this has a number like 0.9.3. It is older than Igor OS 1.

A Voice Preview Edition shows only Igor's number, because there the two are one piece. So do the apps, because Apple or Google looks after the system.

## Is it up to date?

**About** says so beside each number, in Igor Hub and on the device's screen.

| It says | What to do |
|---|---|
| **Up to date** | Nothing |
| **Update ready** | Select **Update** in Igor Hub. It brings Igor, Igor OS, or both |
| **Update needed** | There is a newer Igor OS, but Igor Hub does not have it for this model yet. Igor goes on working and gets its own updates. Only what needs the newer Igor OS is missing, such as choosing another Wi-Fi network on a device from before 0.9.11 |

The apps for Android, iPad and iPhone are updated like other apps, not by Igor Hub.

What is new in each piece is in the [changelog](../homeassistant/CHANGELOG.md), and in Igor Hub when you select the version at the top.
