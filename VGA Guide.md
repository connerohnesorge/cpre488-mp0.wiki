# VGA Guide

- ![img](https://github.com/conneroisu/cpre488/blob/mp0_vivado/mps/MP-0/assets/Incomplete_BD_With_VGA.png)

Components:

- AXI VDMA (AXI Video Direct Memory Access)
- VTC (Video Timing Controller)
- AXI4-Stream (AXI4 Stream to Video Out)

## Overview

The design uses:

- **AXI VDMA (AXI Video Direct Memory Access):** Transfers video frames from memory to the AXI4-Stream domain.
- **VTC (Video Timing Controller):** Generates VGA timing signals (HSYNC, VSYNC).
- **AXI4-Stream to Video Out:** Converts streamed video data into parallel VGA signals.

## VGA Video Output on Basys2 FPGA

### VGA Port Details

The **Basys2 board** uses **10 FPGA signals** for VGA:

- **8-bit color**:
  - 3 bits for **Red (R2, R1, R0)**
  - 3 bits for **Green (G2, G1, G0)**
  - 2 bits for **Blue (B1, B0)**
- **2 sync signals**:
  - **HS (Horizontal Sync)**
  - **VS (Vertical Sync)**

These signals control the raster scan behavior of a VGA monitor.

> A raster scan is the systematic pattern in which an electron beam moves across a CRT (cathode-ray tube) display to create an image, moving horizontally from left to right to draw each line, then quickly returning to the left edge (horizontal retrace) before moving down slightly to start the next line. When it reaches the bottom of the screen, the beam returns to the top (vertical retrace) to begin the next frame. In VGA monitors, this scanning pattern is controlled by synchronization signals (hsync and vsync) that coordinate the timing of these beam movements to ensure proper image formation.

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
