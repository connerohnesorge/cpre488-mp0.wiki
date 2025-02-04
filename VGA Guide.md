---
id: VGA Guide
aliases: []
tags: []
---

# VGA Guide

![vga-incomplete-working-context.png](assets/imgs/vga-incomplete-working-context.png)

APPROX diagram:
![](Pasted%20image%2020250204064004.png)

<details >
<summary>Timing Diagram CHEATSHEET</summary>
   ![vga-timing-dia.png](assets/imgs/vga-timing-dia.png)
   ![](Pasted%20image%2020250204063742.png)
<br>
</details>

Components:

- AXI VDMA (AXI Video Direct Memory Access)
- VTC (Video Timing Controller)
- AXI4-Stream (AXI4 Stream to Video Out)

## Overview

The design uses:

- **AXI VDMA (AXI Video Direct Memory Access):** Transfers video frames from memory to the AXI4-Stream domain.
- **VTC (Video Timing Controller):** Generates VGA timing signals (HSYNC, VSYNC).
- **AXI4-Stream to Video Out:** Converts streamed video data into parallel VGA signals.

## AXI4-Stream to Video Out

![](Pasted%20image%2020250204063531.png)
Inputs:

- [ ] `video_in`
- [ ] `s_axis_video_tdata[23:0]`
- [ ] `s_axis_video_tlast`
- [ ] `s_axis_video_tready`
- [ ] `s_axis_video_tuser`
- [ ] `s_axis_video_tvalid`
- [ ] `+ vtiming_in`
- [ ] `ack`
- [ ] `acken`
- [ ] `aresetn`
- [ ] `fid`
- [ ] `vid_io_out_ce`

### `video_in`

This signal represents the primary video data input, carrying pixel information in AXI4-Stream format. It is a structured signal set used to transfer video frames from an AXI4-Stream source.

### `s_axis_video_tdata[23:0]`

This 24-bit data bus carries the pixel color information. Typically following an RGB888 format; i.e.

- **Bits [23:16]** - Red component (8 bits)
- **Bits [15:8]** - Green component (8 bits)
- **Bits [7:0]** - Blue component (8 bits)

### `s_axis_video_tlast`

This signal marks the last pixel in a scanline (row) of the video frame. It is asserted at the end of each horizontal line to indicate the end of transmission for that row.

### `s_axis_video_tready`

A flow control signal that indicates when the downstream module is ready to accept data. If `tready` is deasserted, the upstream source must pause data transmission.

### `s_axis_video_tuser`

A user-defined sideband signal typically used to indicate the start of a frame, ie **the first pixel**. It is asserted at the beginning of a new video frame (on the first pixel of the first row).

**COMES FROM THE TIMING CONTROLLER**

<details >
<summary>EXAMPLE</summary>
   For example, if a 1920x1080 resolution image is being streamed, tuser will be high for the first pixel (X=0, Y=0) and low for all other pixels in the frame.
<br>
</details>

### `s_axis_video_tvalid`

![](Pasted%20image%2020250204063851.png)

This signal is asserted when valid video data is present on the `s_axis_video_tdata` bus.

The SOF signal may be asserted an arbitrary number of aclk cycles before the first pixel value is presented on tdata, as long as a tvalid is not asserted.

### `+ vtiming_in`

Represents incoming video timing signals that help synchronize video processing. This includes horizontal and vertical synchronization pulses and active video region indicators.

### `ack`

An acknowledgment signal that confirms reception of control signals or commands, ensuring synchronization between processing blocks.

**THIS WILL LIKELY GO BACK TO THE INPUT OF THE TIMING CONTROLLER (either `det_clken` or `gen_clken` or `clken`)**

### `acken`

Acknowledgment enable signal, controlling whether the `ack` signal is actively used in the design.

**THIS WILL LIKELY GO BACK TO THE INPUT OF THE TIMING CONTROLLER (either `det_clken` or `gen_clken` or `clken`)**

### `aresetn`

Active-low asynchronous reset signal used to initialize or reset the module. When `aresetn` is low, the module is held in reset state.

**MAYBE GOES BACK TO TIMING CONTROLLER `resetn`**

### `fid`

Frame Identification signal used to distinguish between odd and even frames in interlaced video formats. It helps maintain correct field sequencing in progressive and interlaced video applications.

### `vid_io_out_ce`

Clock enable signal for video output. This signal ensures proper clocking and timing synchronization between video processing blocks.

## CONTINUE

<!--TODO-->

These signals control the raster scan behavior of a VGA monitor.

<details >
<summary>What is a raster scan?</summary>
   A raster scan is the systematic pattern in which an electron beam moves across a CRT (cathode-ray tube) display to create an image, moving horizontally from left to right to draw each line, then quickly returning to the left edge (horizontal retrace) before moving down slightly to start the next line. When it reaches the bottom of the screen, the beam returns to the top (vertical retrace) to begin the next frame. In VGA monitors, this scanning pattern is controlled by synchronization signals (hsync and vsync) that coordinate the timing of these beam movements to ensure proper image formation.
<br>
</details>

### VGA Timing

For **640×480 @ 60Hz** VGA, the required timing is:

| **Parameter**               | **Pixels** | **Time (µs)** | **Clock Cycles (@ 25MHz pixel clock)** |
| --------------------------- | ---------- | ------------- | -------------------------------------- |
| **Horizontal Sync (HSYNC)** | 800        | 32            | 800                                    |
| Active Video                | 640        | 25.6          | 640                                    |
| Front Porch                 | 16         | 0.64          | 16                                     |
| Sync Pulse                  | 96         | 3.84          | 96                                     |
| Back Porch                  | 48         | 1.92          | 48                                     |
| **Vertical Sync (VSYNC)**   | 525 lines  | 16.7ms        | 525                                    |
| Active Video                | 480        | 15.36ms       | 480                                    |
| Front Porch                 | 10         | 320µs         | 10                                     |
| Sync Pulse                  | 2          | 64µs          | 2                                      |
| Back Porch                  | 33         | 928µs         | 33                                     |

## FPGA Block Design

### AXI VDMA Configuration

- **Mode:** Memory-to-Stream (MM2S)
- **Frame Buffer:** Located in DDR or BRAM.
- **Width & Height:** Set to **640×480**.
- **Pixel Format:** **8-bit per pixel (RGB332)**.

### VTC (Video Timing Controller)

- **Mode:** **Master mode** (Generates VGA sync signals).
- **Timing Configuration:** Matches **VGA 640×480 @ 60Hz**.
- **Outputs:**
  - **h_sync** → HSYNC (Active low)
  - **v_sync** → VSYNC (Active low)
  - **video_active** → High when pixels are valid.

### AXI4-Stream to Video Out

- **Input:** Streamed data from AXI VDMA.
- **Output:** Parallel RGB signals + HSYNC & VSYNC.
- **FIFO Configuration:** Prevents underflows.
- **Clocking:**
  - **Pixel Clock:** **25MHz** (generated using a PLL).
  - **Video Clock:** Matches pixel clock.

## Connecting the Components in Vivado

### Block Connections

1. **AXI VDMA (Memory to Stream)**

   - **MM2S AXI-Stream Output** → **AXI4-Stream to Video Out Input**
   - **AXI Master Bus** → External Memory (DDR/BRAM)
   - **Clock:** **AXI Clock (100MHz)**
   - **Reset:** System Reset

2. **Video Timing Controller (VTC)**

   - **Clock:** **25MHz Pixel Clock**
   - **Sync Outputs:** Connected to AXI4-Stream to Video Out
   - **Mode:** Master mode

3. **AXI4-Stream to Video Out**
   - **AXI4-Stream Input:** From AXI VDMA
   - **Timing Inputs:** From VTC
   - **Parallel RGB Output:** Directly drives VGA signals
   - **Sync Signals:** From VTC

## Testing and Debugging

### Signal Checks

- Ensure **HSYNC and VSYNC match VGA timing**.
- **Monitor AXI4-Stream Data** using **ILA in Vivado**.
- **Check FIFO Buffer Status** in **AXI4-Stream to Video Out**.

### Debugging Underflows

- Increase FIFO depth in **AXI4-Stream to Video Out**.
- Ensure **VDMA MM2S** is fetching frames at the right rate.

## Conclusion

This guide covered:

- **Configuring AXI VDMA, VTC, and AXI4-Stream to Video Out** for VGA.
- **Generating VGA timing in master mode**.
- **FPGA block design and Verilog implementation**.

This setup ensures **smooth video display at 640x480 @ 60Hz VGA** using **Xilinx FPGA with AXI video pipeline**.
