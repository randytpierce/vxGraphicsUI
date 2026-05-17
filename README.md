# vxGraphicsUI

**vxGraphicsUI** is a model graphics viewer designed to assist with the analysis of retrospective runs.

## Overview

![vxGraphicsUI default view](static/img/vxgraphicsui-default.png)

When first launched, the viewer displays:
- **One selector card**
- **One corresponding image window**

These components work together to allow users to select, view, and control model graphics efficiently.

## Selector Card

The selector card contains dropdown menus for:
- **Model**
- **Date**
- **Domain**
- **Image**

Each dropdown defaults to the first available option in its list. The Date, Domain, and Image adjust dynamically according to the Model chosen.
With respect to retro runs, Model will refer to the name of the retro run.

Additional controls on the selector card include:
- A **Play/Pause** button to start or stop image looping
- A **slider control** that allows quick access to any image within the loop

## Image Window

The image window displays a looping sequence of images based on the selections made in the associated selector card. By default, the loop reflects the initial dropdown selections.

## Multi-Window Controls

![vxGraphicsUI default view](static/img/vxgraphicsui-buttons.png)

On the right side of the page are three buttons:

- **“+” (Add)**  
  Adds an additional selector card and image window. There is no limit to the number of selector card/image window pairs that can be created. Each selector card and image window pair is **color-coordinated** using a **thick colored border** around both elements. This visual cue makes it easy to identify which selector card controls which image window, especially when multiple pairs are open.

![vxGraphicsUI default view](static/img/vxgraphicsui-multi-default.png)

- **“-” (Remove)**  
  Removes the most recently added selector card and image window.

- **“Menu”**  
  Opens a global selector card that includes:
  - Dropdown menus for **Date**, **Domain**, and **Product**
  - **Play/Pause** button
  - **Image slider**

![vxGraphicsUI default view](static/img/vxgraphicsui-menu.png)

  This menu does **not** include a Model dropdown. Any changes made in this menu apply to **all open selector cards and image windows**, including loop controls. This allows users to synchronize images and animation loops across multiple windows. This menu cannot be repositioned, but can be closed by clicking **"Menu"** again.

## Independent and Global Behavior

- Each selector card and image window pair operates **independently** by default.
- The **Menu** provides a way to apply shared settings across all windows simultaneously.

## Layout and Interaction

![vxGraphicsUI default view](static/img/vxgraphicsui-multi-custom.png)

- All selector cards and image windows can be repositioned using **click-and-drag**
- Image windows can be **resized** to suit user preferences
