// USB-C powered Wi-Fi temperature sensor: ESP32-C3 module, 3.3 V regulator and a
// TMP102 on I2C.
board("esp32-sensor", { ambient: 40, version: "1.0", color: "black" }); // no size: the smallest board that works

supply("VBUS", { min: 4.4, nom: 5, max: 5.5, amps: 0.5, why: "USB default power: 500 mA, 4.4 V at the device in the worst case, 5.5 V at most" });

// USB-C connector and its protection
part("J1", "usb4105", { GND: "GND", VBUS: "VBUS", CC1: "CC1", CC2: "CC2", Dp1: "USB_DP", Dp2: "USB_DP", Dn1: "USB_DN", Dn2: "USB_DN" });
nc("J1.SBU1", "sideband pins are not used for USB 2.0");
nc("J1.SBU2", "sideband pins are not used for USB 2.0");
res("R1", "5.1k", "CC1", "GND");
res("R2", "5.1k", "CC2", "GND");
part("D1", "usblc6", { "I/O1": "USB_DP", "I/O2": "USB_DN", GND: "GND", VBUS: "VBUS" });
pair("USB_DP", "USB_DN");

// 3.3 V supply
res("R9", "1", "VBUS", "VIN", { size: "1206" }); // damps the peak when the cable is plugged in
part("U1", "tlv75533dyd", { IN: "VIN", EN: "VIN", GND: "GND", "Thermal pad": "GND", OUT: "3V3" });
cap("C1", "4.7uF", "VIN", "GND", { volts: 25, size: "0805" });
cap("C2", "10uF", "3V3", "GND", { volts: 10, size: "0805" });

// Wi-Fi module
part("U2", "esp32c3", {
  "3V3": "3V3", GND: "GND", EN: "EN", IO18: "USB_DN", IO19: "USB_DP", IO4: "SDA", IO5: "SCL", IO6: "ALERT",
  IO2: "IO2", IO8: "IO8", IO9: "BOOT", RXD: "RXD", TXD: "TXD", IO0: "IO0", IO1: "IO1", IO3: "IO3",
});
cap("C3", "10uF", "3V3", "GND", { volts: 10, size: "0805" });
cap("C4", "100nF", "3V3", "GND", { volts: 16 });
res("R3", "10k", "3V3", "EN");
cap("C5", "1uF", "EN", "GND", { volts: 10 });
res("R4", "10k", "3V3", "IO2");
res("R5", "10k", "3V3", "IO8");
nc("U2.IO7", "spare input/output, not needed here");
nc("U2.IO10", "spare input/output, not needed here");

// Temperature sensor, I2C address 0x48 with ADD0 at GND
part("U3", "tmp102", { "V+": "3V3", GND: "GND", ADD0: "GND", SCL: "SCL", SDA: "SDA", ALERT: "ALERT" });
cap("C6", "100nF", "3V3", "GND", { volts: 16 });
res("R6", "4.7k", "3V3", "SCL");
res("R7", "4.7k", "3V3", "SDA");
res("R8", "10k", "3V3", "ALERT");

// Programming and expansion
header("J2", ["3V3", "TXD", "RXD", "BOOT", "EN", "GND"], { label: "UART/BOOT" });
header("J3", ["3V3", "IO0", "IO1", "IO3", "GND"], { label: "IO" });
load("3V3", { amps: 0.02, why: "small sensors on the IO header" });

// Where things should stand
edge("J1", "bottom", { at: "center" });
edge("U2", "top", { at: "center", over: 6 }); // the antenna reaches over the edge
edge("J2", "left");
edge("J3", "right");
near("D1", "J1.A6", 8);
near("R1", "J1.A5", 6);
near("R2", "J1.B5", 6);
away("U3", "U1", 10); // it must measure the room, not the regulator
away("U3", "U2", 4);
