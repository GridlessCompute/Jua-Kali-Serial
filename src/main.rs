// use dalybms_lib::serialport::DalyBMS;
use reqwest::blocking::{Body, Client};
use serde::{Deserialize, Serialize};
use serialport::SerialPort;
use std::{thread::sleep, time::Duration};

fn main() {
    let client = Client::builder()
        .unix_socket("/tmp/bluecollar.sock")
        .build()
        .expect("Failed to create client");
    let mut arduino = serialport::new("/dev/ttyUSB0", 9600)
        .timeout(Duration::from_millis(100))
        .open()
        .expect("Failed to create arduino");
    // let mut bms = new_bms("/dev/ttyUSB1".to_string());

    loop {
        arduino_read(&mut arduino, &client);
        // bms_get_soc(&mut bms, &client);
        sleep(Duration::from_secs(5));
    }
}

#[derive(Debug, Serialize, Deserialize)]
struct SerialMsg {
    pub message: String,
    pub id: String,
}

impl From<SerialMsg> for Body {
    fn from(res: SerialMsg) -> Self {
        let mut msg = res.message.to_owned();
        msg.push_str(&res.id);
        Body::from(msg)
    }
}

// Arduino
fn arduino_read(arduino: &mut Box<dyn SerialPort>, client: &Client) {
    let mut arduino_buffer: Vec<u8> = vec![0; 8];
    match arduino.read_exact(arduino_buffer.as_mut_slice()) {
        Ok(()) => {
            let check_1 = arduino_buffer[0];
            let check_2 = arduino_buffer[1];
            let dev_id = arduino_buffer[2];
            let msg_size = arduino_buffer[3];
            let msg_1 = arduino_buffer[4];
            let msg_2 = arduino_buffer[5];
            let msg_3 = arduino_buffer[6];
            let msg_4 = arduino_buffer[7];

            if check_1 == 0xAA && check_2 == 0xBB {
                let bytes: [u8; 4] = [msg_1, msg_2, msg_3, msg_4];
                let serial_data = f32::from_ne_bytes(bytes);
                let status = send_serial(client, serial_data, dev_id);

                println!(
                    "Received: {:X} {:X} | Size: {} | ID: {} | {} ",
                    check_1, check_2, dev_id, msg_size, serial_data
                );
                println!("POST status: {}", status);
            }
        }
        Err(ref e) if e.kind() == std::io::ErrorKind::TimedOut => (),
        Err(e) => eprint!("Error reading from serial port: {}", e),
    }
}

fn send_serial(client: &Client, amps: f32, id: u8) -> String {
    let b = SerialMsg {
        message: amps.to_string(),
        id: id.to_string(),
    };

    let res = client
        .post("http://localhost/amps")
        .body(b)
        .send()
        .expect("Failed to POST");
    res.status().as_str().to_string()
}

// BMS code
// fn new_bms(port: String) -> DalyBMS {
//     let mut bms = DalyBMS::new(port.as_str()).unwrap();
//     bms.set_timeout(Duration::from_millis(150)).unwrap();
//     bms.set_retry(3);
//     bms
// }
//
// fn bms_get_soc(bms: &mut DalyBMS, client: &Client) {
//     match bms.get_soc() {
//         Ok(soc) => {
//             let res_percent = send_soc_percent(client, soc.soc_percent);
//             let res_voltage = send_voltage_total(client, soc.total_voltage);
//             let res_current = send_current(client, soc.current);
//
//             println!(
//                 "SOC: {:.1}%, voltage: {:.1}V,  Current: {:.1}A",
//                 soc.soc_percent, soc.total_voltage, soc.current
//             );
//             println!(
//                 "POST Status: %-{} V-{} A-{}",
//                 res_percent, res_voltage, res_current
//             );
//         }
//         Err(e) => {
//             eprintln!("Error getting SOC: {:?}", e);
//         }
//     }
// }
//
// fn send_soc_percent(client: &Client, percent: f32) -> String {
//     let b = AmpsMsg {
//         message: percent.to_string(),
//     };
//     let res = client
//         .post("http://localhost/bms/soc")
//         .body(b)
//         .send()
//         .expect("Failes to POST to /bms/soc");
//
//     res.status().as_str().to_string()
// }
//
// fn send_voltage_total(client: &Client, voltage_total: f32) -> String {
//     let b = AmpsMsg {
//         message: voltage_total.to_string(),
//     };
//     let res = client
//         .post("http://localhost/bms/voltage")
//         .body(b)
//         .send()
//         .expect("Failes to POST to /bms/soc");
//
//     res.status().as_str().to_string()
// }
//
// fn send_current(client: &Client, current: f32) -> String {
//     let b = AmpsMsg {
//         message: current.to_string(),
//     };
//     let res = client
//         .post("http://localhost/bms/current")
//         .body(b)
//         .send()
//         .expect("Failes to POST to /bms/soc");
//
//     res.status().as_str().to_string()
// }
