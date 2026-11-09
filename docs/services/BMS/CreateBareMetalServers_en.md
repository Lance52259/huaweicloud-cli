# CreateBareMetalServers

This API is used to create one or more BMSs.Logging in to a BMS can be authenticated using either a key pair or password. For security purposes, you are advised to use key pair authentication.

- Service: BMS (BMS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/baremetalservers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server.availability_zone
    required    string    body    Specifies the name of the AZ where the BMS is located. See Regions and Endpoints.
  --server.flavorRef
    required    string    body    Specifies the flavor ID of the BMS. The format is physical.x.x. You can obtain the flavor ID from the BMS console or using the Querying BMS Flavors (Native OpenStack API) API. NOTE:For details about the images supported by different BMS flavors, see OSs Supported by Different Types of BMSs. Only DeC tenants can apply for BMSs using the physical.x.x.hba flavor, and only DESS disks can be attached to BMSs using this flavor.
  --server.imageRef
    required    string    body    Specifies the image ID or image resource URL used for creating the BMS. The ID is in the format of a Universally Unique Identifier (UUID). You can obtain the image ID from the IMS console or by following the instructions in Querying Images in Image Management Service API Reference. When using an API to query images, you can add the field ?virtual_env_type=Ironic to filter BMS images.
  --server.metadata.op_svc_userid
    required    string    body    Specifies the user ID. You can obtain the user ID from My Credential on the management console.
  --server.name
    required    string    body    Specifies the BMS name. Value range: The value can contain a maximum of 63 characters consisting of letters (case-insensitive), digits, underscores (_), hyphens (-), and periods (.). If more than one BMS is to be created, tags similar to -0000 will be automatically added to the end of the BMS names during the creation. In this case, the BMS name contains 1 to 58 characters.
  --server.nics.[N].subnet_id
    required    string    body    Specifies the subnet information of a BMS NIC. The value must be the ID of the subnet (network_id) created in the VPC specified by vpcid and in the format of UUID. You can obtain the subnet ID (network_id) from the VPC console or by following the instructions in Querying Subnets in Virtual Private Cloud API Reference.
  --server.vpcid
    required    string    body    Specifies the ID of the VPC to which the BMS belongs. The value is in UUID format. You can obtain the VPC ID from the network console or by following the instructions in Querying VPC Details in Virtual Private Cloud API Reference.
  --server.adminPass
    optional    string    body    Specifies the initial login password of the administrator account for logging in to a BMS using password authentication. The Linux administrator is root, and the Windows administrator is Administrator. Password complexity requirements: Contains 8 to 26 characters. Contains at least three of the following character types: uppercase letters, lowercase letters, digits, and special characters !@$%^-_=+[{}]:,./? (Linux OSs) Cannot contain the username or the username in reverse. (Windows OSs) Cannot contain the username, the username in reverse order, or more than two consecutive characters in the username.
  --server.count
    optional    integer    body    Specifies the number of BMSs to be created. Constraints: If this parameter is not specified, the default value is 1. If the quota is sufficient, the maximum value is 24.
  --server.data_volumes.[N].cluster_id
    optional    string    body    Specifies the ID of the storage pool to which BMS data disks belong. NOTE:This parameter is required when Dedicated Distributed Storage Service (DSS) is used.
  --server.data_volumes.[N].cluster_type
    optional    string    body    Specifies the storage type of BMS data disks. An example value is DSS, which indicates the DSS service. NOTE:This parameter is required when DSS is used.
  --server.data_volumes.[N].metadata.__system__cmkid
    optional    string    body    Specifies the CMK ID, which indicates encryption in metadata. This parameter is used with __system__encrypted.
    
    NOTE:
    
    - For details about how to obtain the CMK ID, [see Querying the List of CMKs](https://support.huaweicloud.com/intl/en-us/api-dew/ListKeys.html).
  --server.data_volumes.[N].metadata.__system__encrypted
    optional    string    body    Specifies encryption in metadata. The value can be 0 (encryption disabled) or 1 (encryption enabled).
    
    If this parameter does not exist, the disk will not be encrypted by default.
  --server.data_volumes.[N].shareable
    optional    boolean    body    Specifies whether the disk is shareable. true: shared EVS disk false: common EVS disk The default value is false.
  --server.data_volumes.[N].size
    optional    integer    body    Specifies the data disk size (GB). The value ranges from 10 to 32768.
  --server.data_volumes.[N].volumetype
    optional    string    body    Specifies the BMS data disk type. The disk type must match the available disk type. GPSSD: general-purpose SSD disk type SAS: high I/O disk type SSD: ultra-high I/O disk type
  --server.extendparam.chargingMode
    optional    string    body    Specifies the billing mode. The value can be prePaid (yearly/monthly) or postPaid (pay-per-use). The default value is prePaid.
  --server.extendparam.enterprise_project_id
    optional    string    body    Specifies the ID of the enterprise project to which the BMS belongs.
  --server.extendparam.isAutoPay
    optional    string    body    Specifies whether the order is automatically or manually paid. true: The order will be automatically paid. false: You must manually pay the order. NOTE:This parameter is valid when chargingMode is set to prePaid. If this parameter is not specified or is left blank, manual payment is required.
  --server.extendparam.isAutoRenew
    optional    string    body    Specifies whether auto renewal is enabled. true: indicates that auto renewal is enabled. false: indicates that auto renewal is disabled. NOTE:This parameter is valid when chargingMode is set to prePaid. If this parameter is not specified or is left blank, auto renewal is disabled.
  --server.extendparam.periodNum
    optional    integer    body    Specifies the number of subscription periods. Value range:If periodType is month, the value ranges from 1 to 9. If periodType is year, the value is 1. NOTE:This parameter is valid and mandatory if chargingMode is set to prePaid.
  --server.extendparam.periodType
    optional    string    body    Specifies the subscription period. Value range:month: indicates that the subscription unit is month. year: indicates that the subscription unit is year. NOTE:This parameter is valid and mandatory if chargingMode is set to prePaid.
  --server.extendparam.regionID
    optional    string    body    Specifies the ID of the region where the BMS resides. See Regions and Endpoints.
  --server.key_name
    optional    string    body    Specifies the name of a key pair. This is an extended attribute. To log in to BMSs using an SSH key pair, set the value to the name of an existing private key. You can create a key pair using the Creating and Importing an SSH Key Pair (Native OpenStack API) API, or query existing key pairs using the Querying SSH Key Pairs (Native OpenStack API) API. Constraints: If both key_name and user_data are specified, user_data only injects user data. When a Windows image is used to create a BMS, this parameter cannot be left blank because the Windows image supports only login using a key. To log in to a Windows BMS, decrypt the key pair to obtain a password and use it to remotely log in to the BMS. For details, see Logging In to a BMS Remotely Using MSTSC.
  --server.metadata.BYOL
    optional    string    body    Specifies whether a license is provided. The value can be true or false.
  --server.metadata.admin_pass
    optional    string    body    Specifies the password of the administrator of the BMS created using a Windows image. An example value is cloud.1234. Password complexity requirements:Contains 8 to 26 characters. Contains at least three of the following character types: uppercase letters, lowercase letters, digits, and special characters !@$%^-_=+[{}]:,./? Cannot contain the username, the username in reverse, or more than two consecutive characters in the username.
  --server.metadata.agency_name
    optional    string    body    Specifies the IAM agency name.An agency provides a temporary security credential for accessing a BMS. The agency is created by the tenant administrator on the IAM console. NOTE:To obtain and update an agency, perform the following steps:You can obtain a valid agency name by using the Listing Agencies API provided by IAM. Use the Updating the Metadata of a BMS API to change the value of field agency_name in the metadata to the new agency name.
  --server.metadata_options.http_endpoint
    optional    string    body    Whether to disable the IMDS service.
  --server.metadata_options.http_tokens
    optional    string    body    Whether a token is required.
  --server.nics.[N].allowed_address_pairs.[N].ip_address
    optional    string    body    Specifies the IP address.
    The IP address cannot be 0.0.0.0/0.
    Configure an independent security group for the port if a large CIDR block (subnet mask less than 24) is configured for parameter allowed_address_pairs.
  --server.nics.[N].allowed_address_pairs.[N].mac_address
    optional    string    body    Specifies the MAC address.
  --server.nics.[N].ip_address
    optional    string    body    Specifies the IPv4 address of a BMS NIC. Constraints:If this parameter is left blank or set to "", an unused IP address in the subnet of this network is automatically assigned as the IP address of the NIC. If this parameter is specified, its value must be an unused IP address in the network segment of the subnet.
  --server.publicip.eip.bandwidth.chargemode
    optional    string    body    Specifies the bandwidth billing mode. The value can be traffic or bandwidth. If this field is not specified, the billing mode is bandwidth.
  --server.publicip.eip.bandwidth.id
    optional    string    body    Specifies the shared bandwidth ID. You can specify an existing shared bandwidth when applying for an EIP with a WHOLE bandwidth. NOTE: This parameter is mandatory when sharetype is set to WHOLE.
  --server.publicip.eip.bandwidth.name
    optional    string    body    Specifies the bandwidth name.
  --server.publicip.eip.bandwidth.sharetype
    optional    string    body    Specifies the bandwidth sharing type. Value PER indicates dedicated bandwidth and WHOLE indicates shared bandwidth.
  --server.publicip.eip.bandwidth.size
    optional    integer    body    The value ranges from 5 Mbit/s to 2000 Mbit/s by default. (The specific range may vary depending on the configuration in each region. You can view the bandwidth range of each region on the management console.) Specifies the bandwidth (Mbit/s). The minimum shared bandwidth is 5 Mbit/s by default. NOTE:If a decimal fraction (for example 10.2) or a character string (for example 10) is specified, the specified value will be automatically converted to an integer. If the bandwidth is less than 300 Mbit/s, the step is 1 Mbit/s. If the bandwidth is from 300 Mbit/s to 1000 Mbit/s, the step is 50 Mbit/s. If the bandwidth is from 1000 Mbit/s to 2000 Mbit/s, the step is 1000 Mbit/s. This parameter is mandatory when sharetype is set to PER and is optional when sharetype is set to WHOLE with an ID specified.
  --server.publicip.eip.extendparam.chargingMode
    optional    string    body    Specifies the billing mode of an EIP. If the bandwidth billing mode is bandwidth, both prePaid and postPaid are supported. If the bandwidth billing mode is traffic, only postPaid is supported. Value range:prePaid: indicates the yearly/monthly billing mode. postPaid: indicates the pay-per-use billing mode. NOTE:If sharetype in the bandwidth field is set to WHOLE with an ID specified, only pay-per-use EIPs are allowed and parameter prePaid is unavailable.
  --server.publicip.eip.iptype
    optional    string    body    Specifies the EIP type. Enumerated values: 5_bgp and 5_sbgp For details, see the publicip field in Assigning an EIP in Elastic IP API Reference.
  --server.publicip.id
    optional    string    body    Specifies the ID of an existing EIP assigned to the BMS. The value is in UUID format. You can obtain the EIP ID from the network console or by following the instructions in Querying EIPs in Elastic IP API Reference. Constraints:Only EIPs in the DOWN state can be assigned. Existing EIPs cannot be used for creating BMSs in a batch. That is, this parameter is invalid in such a case.
  --server.root_volume.cluster_id
    optional    string    body    Specifies the ID of the storage pool to which the BMS system disk belongs. NOTE:This parameter is required when Dedicated Distributed Storage Service (DSS) is used.
  --server.root_volume.cluster_type
    optional    string    body    Specifies the storage type of the BMS system disk. An example value is DSS, which indicates the DSS service. NOTE:This parameter is required when DSS is used.
  --server.root_volume.metadata.__system__cmkid
    optional    string    body    Specifies the CMK ID, which indicates encryption in metadata. This parameter is used with __system__encrypted.
    
    NOTE:
    
    - For details about how to obtain the CMK ID, [see Querying the List of CMKs](https://support.huaweicloud.com/intl/en-us/api-dew/ListKeys.html).
  --server.root_volume.metadata.__system__encrypted
    optional    string    body    Specifies encryption in metadata. The value can be 0 (encryption disabled) or 1 (encryption enabled).
    
    If this parameter does not exist, the disk will not be encrypted by default.
  --server.root_volume.size
    optional    integer    body    Specifies the system disk size (GB). The value ranges from 40 to 1024. Constraints:The system disk size must be greater than or equal to the minimum system disk size of the image (min_disk attribute).
  --server.root_volume.volumetype
    optional    string    body    Specifies the BMS system disk type. The disk type must match the available disk type. GPSSD: general-purpose SSD disk type SAS: high I/O disk type SSD: ultra-high I/O disk type
  --server.schedulerHints.dec_baremetal
    optional    string    body    Specifies whether to create the BMS in a DeC. The value can be share or dedicate. Constraints:If this parameter is not specified, the default value is share. To create a BMS in a DeC, set this parameter to dedicate.
  --server.security_groups.[N].id
    optional    string    body    Specifies the security group ID, which takes effect for all NICs configured for the BMS. If this parameter is not specified, the default security group is bound to the BMS. If this parameter is required (in UUID format), use the ID of an existing security group. For details about how to obtain existing security groups, see Querying Security Groups in Virtual Private Cloud API Reference.
  --server.server_tags.[N].key
    optional    string    body    Specifies the tag key.It contains a maximum of 36 Unicode characters.It cannot be left blank.It cannot contain ASCII characters (0–31) or special characters. The tag key of a BMS must be unique.
  --server.server_tags.[N].value
    optional    string    body    Specifies the tag value.A tag value contains a maximum of 43 Unicode characters and can be left blank.It cannot contain ASCII characters (0–31) or special characters.
  --server.user_data
    optional    string    body    Specifies the user data to be injected during the BMS creation. Text, text files, and .gzip files can be injected. Constraints:The content to be injected must be encoded with base64. The maximum size of the content to be injected (before encoding) is 32 KB. If key_name is not specified, the password of user root for logging in to the BMS will be injected by default. This parameter is mandatory when you create a Linux BMS using the password authentication mode. Its value is the initial user root password. Password complexity requirements: Contains 8 to 26 characters. Contains at least three of the following character types: uppercase letters, lowercase letters, digits, and special characters !@$%^-_=+[{}]:,./? An example is as follows:Use a plaintext password (risky in security), for example, cloud.1234.#!/bin/bash echo 'root:Cloud.1234' | chpasswd ;Use a password. #!/bin/bash echo 'root:$6$V6azyeLwcD3CHlpY$BN3VVq18fmCkj66B4zdHLWevqcxlig' | chpasswd -e where, $6$V6azyeLwcD3CHlpY$BN3VVq18fmCkj66B4zdHLWevqcxlig is the ciphertext password
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud BMS CreateBareMetalServers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BMS CreateBareMetalServers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "server": {
      "adminPass": "string",
      "availability_zone": "string",
      "count": 0,
      "data_volumes": [
        {
          "cluster_id": "string",
          "cluster_type": "DSS",
          "metadata": {
            "__system__cmkid": "1189efbf-d48b-46ad-a823-94b942e2a000",
            "__system__encrypted": "0"
          },
          "shareable": true,
          "size": 0,
          "volumetype": "GPSSD"
        }
      ],
      "extendparam": {
        "chargingMode": "prePaid",
        "enterprise_project_id": "string",
        "isAutoPay": "string",
        "isAutoRenew": "string",
        "periodNum": 0,
        "periodType": "month",
        "regionID": "string"
      },
      "flavorRef": "string",
      "imageRef": "string",
      "key_name": "string",
      "metadata": {
        "BYOL": "string",
        "admin_pass": "string",
        "agency_name": "string",
        "op_svc_userid": "string"
      },
      "metadata_options": {
        "http_endpoint": "enabled",
        "http_tokens": "optional"
      },
      "name": "string",
      "nics": [
        {
          "allowed_address_pairs": [
            {
              "ip_address": "string",
              "mac_address": "string"
            }
          ],
          "ip_address": "string",
          "subnet_id": "string"
        }
      ],
      "publicip": {
        "eip": {
          "bandwidth": {
            "chargemode": "traffic",
            "id": "string",
            "name": "string",
            "sharetype": "PER",
            "size": 0
          },
          "extendparam": {
            "chargingMode": "prePaid"
          },
          "iptype": "5_bgp"
        },
        "id": "string"
      },
      "root_volume": {
        "cluster_id": "string",
        "cluster_type": "DSS",
        "metadata": {
          "__system__cmkid": "1189efbf-d48b-46ad-a823-94b942e2a000",
          "__system__encrypted": "0"
        },
        "size": 0,
        "volumetype": "GPSSD"
      },
      "schedulerHints": {
        "dec_baremetal": "share"
      },
      "security_groups": [
        {
          "id": "string"
        }
      ],
      "server_tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "user_data": "string",
      "vpcid": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud BMS CreateBareMetalServers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  order_id
    string    Specifies the order ID returned after an order is submitted.
  job_id
    string    Specifies the task ID returned after a task command is issued.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "order_id": "CS18020810083A4GP"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
