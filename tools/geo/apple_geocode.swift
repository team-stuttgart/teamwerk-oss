// Queries Apple's geocoder (CLGeocoder) and Apple Maps search (MKLocalSearch) —
// the same services Apple Maps uses — and prints the results as JSON.
//
// usage: apple_geocode <lat> <lon> <mode>:<query> [<mode>:<query> ...]
//   mode  geocode | search      lat/lon bias the search region (30 km box)
// output: one JSON array, one entry per job: {"mode","query","error","results":[...]}
import CoreLocation
import Foundation
import MapKit

func waitUntil(_ done: () -> Bool, timeout: TimeInterval = 15) {
    let start = Date()
    while !done() && Date().timeIntervalSince(start) < timeout {
        RunLoop.main.run(until: Date().addingTimeInterval(0.05))
    }
}

func describe(_ p: CLPlacemark, name: String? = nil) -> [String: Any] {
    let c = p.location?.coordinate ?? kCLLocationCoordinate2DInvalid
    return [
        "lat": c.latitude, "lon": c.longitude,
        "name": name ?? p.name ?? "",
        "street": p.thoroughfare ?? "", "number": p.subThoroughfare ?? "",
        "postcode": p.postalCode ?? "", "city": p.locality ?? "",
        "isPOI": (p.areasOfInterest?.isEmpty == false) || name != nil && name != p.name,
    ]
}

let argv = CommandLine.arguments
guard argv.count >= 4, let lat = Double(argv[1]), let lon = Double(argv[2]) else {
    FileHandle.standardError.write("usage: apple_geocode <lat> <lon> <mode>:<query> ...\n".data(using: .utf8)!)
    exit(2)
}
let region = MKCoordinateRegion(
    center: CLLocationCoordinate2D(latitude: lat, longitude: lon),
    latitudinalMeters: 30000, longitudinalMeters: 30000)

let geocoder = CLGeocoder()
var output: [[String: Any]] = []

for job in argv.dropFirst(3) {
    guard let sep = job.firstIndex(of: ":") else { continue }
    let mode = String(job[..<sep]), query = String(job[job.index(after: sep)...])
    var entry: [String: Any] = ["mode": mode, "query": query, "results": []]
    var done = false

    switch mode {
    case "geocode":
        geocoder.geocodeAddressString(query, in: nil, preferredLocale: Locale(identifier: "de_DE")) { pms, err in
            if let err { entry["error"] = err.localizedDescription }
            entry["results"] = (pms ?? []).map { describe($0) }
            done = true
        }
    case "search":
        let req = MKLocalSearch.Request()
        req.naturalLanguageQuery = query
        req.region = region
        MKLocalSearch(request: req).start { resp, err in
            if let err { entry["error"] = err.localizedDescription }
            entry["results"] = (resp?.mapItems ?? []).prefix(5).map { item -> [String: Any] in
                var d = describe(item.placemark, name: item.name)
                // MKMapItem carries a point-of-interest category only for real places.
                d["isPOI"] = item.pointOfInterestCategory != nil
                return d
            }
            done = true
        }
    default:
        entry["error"] = "unknown mode \(mode)"
        done = true
    }
    waitUntil { done }
    if !done { entry["error"] = "timeout" }
    output.append(entry)
}

let data = try JSONSerialization.data(withJSONObject: output, options: [.sortedKeys])
FileHandle.standardOutput.write(data)
