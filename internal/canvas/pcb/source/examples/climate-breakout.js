// Humidity and temperature sensor breakout: 5 V in, a 3.3 V regulator, an HDC3020
// on I2C and a power LED.
board("climate-breakout", { ambient: 40, version: "1.0", color: "blue" }); // no size: the smallest board that works

supply("5V", { min: 4.5, nom: 5, max: 5.5, amps: 0.5, why: "assumption: an ordinary 5 V supply with 10 % tolerance at J1" });

// 5 V input and 3.3 V regulator
header("J1", ["5V", "GND"], { label: "5V IN" });
part("U1", "mcp1703a", { VIN: "5V", GND: "GND", VOUT: "3V3" });
cap("C1", "10uF", "5V", "GND", { volts: 25, size: "1206" }); // not smaller than C2, datasheet page 13
cap("C2", "4.7uF", "3V3", "GND", { volts: 16, size: "0805" });

// Sensor, I2C address 0x44 with ADDR and ADDR1 at GND
part("U2", "hdc3020", { VDD: "3V3", GND: "GND", SDA: "SDA", SCL: "SCL", ADDR: "GND", ADDR1: "GND", RESET: "3V3" });
nc("U2.ALERT", "not brought out; datasheet page 4: must be left floating if not used");
nc("U2.9", "datasheet page 4: the thermal pad is best left floating, that keeps the sensor isolated");
cap("C3", "100nF", "3V3", "GND", { volts: 16 });
res("R1", "4.7k", "3V3", "SDA");
res("R2", "4.7k", "3V3", "SCL");

// Power LED behind the regulator, so that it shows whether that works
res("R3", "1k", "3V3", "LED_A");
part("D1", "vlmt3100", { A: "LED_A", C: "GND" });

header("J2", ["3V3", "SDA", "SCL", "GND"], { label: "I2C" });
load("3V3", { amps: 0.02, why: "small loads on the 3V3 pin of J2" });

// Where things should stand
edge("J1", "left");
edge("J2", "right");
away("U2", "U1", 10); // it must measure the room, not the regulator
away("U2", "D1", 5);
slot("SL1", { length: 6, between: ["U1", "U2"] }); // keeps the warmth of the regulator away
