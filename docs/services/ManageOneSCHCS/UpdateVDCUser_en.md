# UpdateVDCUser

Modifying User Information.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -X PUT  "https://ip:port/rest/vdc/v3.2/users/{user_id}"
```
|SLA Item|Definition|
|-----|-----|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|60 times/minute|
|Throughput|10 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/vdc/v3.2/users/{{user_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --user_id
    required    string    path    Indicates the user ID.
  --user.access_mode
    optional    string    body    Access type. The value can be 0, 1, or 2. 0 indicates Console access or programmatic access. 1 indicates Console access. 2 indicates Programmatic access.
  --user.areacode
    optional    string    body    International area code. A string of at most 10 digits.
  --user.description
    optional    string    body    Description information. A string of 1 to 255 characters that cannot contain angle brackets (<>).
  --user.display_name
    optional    string    body    The alias of Username. The value cannot contain angle brackets (<>).Enter a value containing 0 to 128 characters.
  --user.email
    optional    string    body    email.A string of 0 to 64 characters.
  --user.enabled
    optional    string    body    User status. The value can be true (default) or false. False indicates that the user is in the suspended state and not allowed to log in.
  --user.is_encrypt
    optional    boolean    body    Whether encrypt the password. The value can be true or false (default). Value ture indicates that the password is encrypted.
  --user.phone
    optional    string    body    Mobile number, which can contain up to 32 digits. If you want to use a Chinese mobile number, the value must contain 11 digits.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS UpdateVDCUser --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS UpdateVDCUser --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "user": {
      "access_mode": "value",
      "areacode": "value",
      "description": "value",
      "display_name": "value",
      "email": "value",
      "enabled": "value",
      "is_encrypt": true,
      "phone": "value"
    }
  },
  "path": {
    "user_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS UpdateVDCUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

No built-in error code data for this service.
