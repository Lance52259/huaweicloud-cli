# ListCloudPhoneImages

This API is used to query available cloud phone images by project ID.

- Service: CPH (CPH)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cloud-phone/phone-images`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --image_type
    optional    string    query    Specifies the image type. The value can be **public** (public images), **private** (private images), **share** (shared images), or **all** (all images).
```

## Examples

```bash
hcloud CPH ListCloudPhoneImages --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the unique request ID.
  phone_images.[N].image_name
    string    Specifies the cloud phone image name. The value can contain a maximum of 128 bytes.
  phone_images.[N].os_type
    string    Specifies the image OS type, which can contain a maximum of 16 bytes.
  phone_images.[N].is_public
    integer    Image type
    - 1: public image
    - 2: private image
  phone_images.[N].os_name
    string    Specifies the cloud phone OS, which can contain a maximum of 36 bytes.
  phone_images.[N].image_label
    string    Specifies the cloud phone specifications to which the image applies.
    - cloud_phone: applicable to physical.rx1.xlarge cloud phone servers
    - cloud_phone_1620: applicable to cloud phone servers of the physical.kg1.4xlarge.cp type
    - cloud_game: cloud mobile game servers of the physical.rx1.xlarge.cg type
    - cloud_game_1620: applicable to cloud mobile game servers of the physical.kg1.4xlarge.cg type
    - qemu_phone: applicable to qemu cloud phones on physical.rx1.xlarge cloud phones
  phone_images.[N].image_id
    string    Specifies the unique identifier of the cloud phone image. The value can contain a maximum of 32 bytes.
  phone_images.[N].is_support_encrypt
    boolean    Specifies whether the current image supports file-level encryption.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "phone_images": [
    {
      "image_id": "20032420200401a60b0003a99684b8ea",
      "image_label": "cloud_game",
      "image_name": "AOSP",
      "is_public": 1,
      "os_name": "AOSP7.1.1",
      "os_type": "aosp"
    },
    {
      "image_id": "20032120200330a20b000eae5b8c01e6",
      "image_label": "cloud_phone",
      "image_name": "AOSP",
      "is_public": 1,
      "os_name": "AOSP7.1.1",
      "os_type": "aosp"
    },
    {
      "image_id": "be4d231e44d2a4ccf612660a473fe1e3",
      "image_label": "qemu_phone",
      "image_name": "AOSP",
      "is_public": 1,
      "os_name": "AOSP7.0.0",
      "os_type": "aosp"
    }
  ],
  "request_id": "5aac6ab146ba76e5b12a3d00a03a9869"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
