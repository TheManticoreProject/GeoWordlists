#!/usr/bin/env python3
# -*- coding: utf-8 -*-
# File name          : update.py
# Author             : Podalirius (@podalirius_)
# Date created       : 28 May 2023

import json
import sys
import requests


srcurl = "https://datanova.laposte.fr/explore/dataset/laposte_hexasmal/download?format=json&timezone=Europe/Berlin&use_labels_for_header=false"

def format_commune(commune_name):
    # Splitter
    buffer = ""
    commune_name_parts = []
    for element in commune_name.split(' '):
        if len(element) == 1 and element != "Y":
            buffer = element + "'"
        else:
            part = (buffer + element).lower()
            # First letter in uppercase
            commune_name_parts.append(part.capitalize())
            buffer = ""
    return ' '.join(commune_name_parts)


if __name__ == '__main__':
    print("[+] Downloading 'laposte_hexasmal.json' ... ", end="")
    sys.stdout.flush()
    with open('laposte_hexasmal.json', 'r') as f:
        data = json.load(f)
    print("done.")

    # Normalize
    print("[+] Normalizing commune names in 'laposte_hexasmal.json' ... ", end="")
    sys.stdout.flush()
    newdata = []
    for k in range(len(data)):
        data[k]["fields"]["nom_de_la_commune"] = format_commune(data[k]["fields"]["nom_de_la_commune"])
        if "coordonnees_geographiques" in data[k].keys():
            latitude, longitude = data[k]["coordonnees_geographiques"][::-1]
        else:
            latitude = data[k]["geometry"]["coordinates"]["latitude"]
            longitude = data[k]["geometry"]["coordinates"]["longitude"]
        newdata.append({
            "country_code": "FR",
            "postal_code": data[k]["fields"]["code_postal"],
            "place_name": data[k]["fields"]["nom_de_la_commune"],
            "latitude": latitude,
            "longitude": longitude
        })
    print("done.")

    # Write new data
    print("[+] Writing 'data.json' ... ", end="")
    sys.stdout.flush()
    f = open("france_data.go", "w")
    f.write("package france\n\n")
    f.write("import \"github.com/TheManticoreProject/GeoWordlists/core/models\"\n\n")
    f.write("var DatasetFrance = []models.CityEntry{\n")
    for entry in newdata:
        f.write(
            "\t{CountryCode: \"%s\", PostalCode: \"%s\", PlaceName: \"%s\", Latitude: %f, Longitude: %f},\n" % (
                entry['country_code'], entry['postal_code'], entry['place_name'], entry['latitude'], entry['longitude']
            )
        )
    f.write("}\n")
    f.close()

    print("done.")