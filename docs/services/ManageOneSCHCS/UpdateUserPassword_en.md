# UpdateUserPassword

Modifying the User Password.
This API has been discarded. It can be replaced by PUT /rest/vdc/v3.0/users/{user_id}/reset-password.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******"  -d "{json}" -X PUT "https://ip:port/rest/vdc/v3.0/users/02a360946d0c432ead6af207d4221813/password"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|60 times/minute|
|Throughput|10 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/vdc/v3.0/users/{{user_id}}/password`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --user_id
    required    string    path    User ID. A string of 1 to 36 characters.
  --user.original_password
    required    string    body    Old password. A string of 8 to 32 characters that contain special characters (except < and >) and two types of uppercase letters, lowercase letters, and digits. The password cannot contain the username or the username spelled backwards.
  --user.password
    required    string    body    Password. A string of 8 to 32 characters that contain special characters (except < and >) and two types of uppercase letters, lowercase letters, and digits. The password cannot contain the username or username in reversed order.
  --user.is_encrypt
    optional    boolean    body    Whether encrypt the password. The value can be true or false (default). Value ture indicates that the password is encrypted.
```

## Examples

1. Run `hcloud ManageOneSCHCS UpdateUserPassword --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS UpdateUserPassword --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "user": {
      "is_encrypt": true,
      "original_password": "value",
      "password": "value"
    }
  },
  "path": {
    "user_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS UpdateUserPassword --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
