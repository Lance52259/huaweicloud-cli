# ResetUserPassword

Reset the user password.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******"  -d "{json}" -X PUT "https://ip:port/rest/vdc/v3.0/users/2ab7110a69b24b91861264b62ab36e23/reset-password"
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
- Request: `PUT /rest/vdc/v3.0/users/{{user_id}}/reset-password`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --user_id
    required    string    path    User ID. A string of 1 to 36 characters.
  --user.password
    required    string    body    Password. A string of 8 to 32 characters that contain special characters (except < and >) and two types of uppercase letters, lowercase letters, and digits. The password cannot contain the username or username in reversed order.
  --user.is_encrypt
    optional    boolean    body    Whether encrypt the password. The value can be true or false (default). Value true indicates that the password is encrypted.
```

## Examples

```bash
hcloud ManageOneSCHCS ResetUserPassword --cli-profile=profileName --user_id=value --user.password=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
