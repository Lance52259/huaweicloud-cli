# ListAllResources

This API is used to query all resources under your account and you must have the rms:resources:list permissions.

- Service: RMS (RMS)
- API Version: v1
- Request: `GET /v1/resource-manager/domains/{{domain_id}}/all-resources`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Specifies the domain ID.
  --ep_id
    optional    string    query    Specifies the enterprise project ID.
  --id
    optional    string    query    Specifies the resource ID.
  --limit
    optional    integer    query    Specifies the maximum number of resources to return.
  --marker
    optional    string    query    Specifies the pagination parameter. You can use the marker value returned in the previous request as the number of the first page of records to return in this request.
  --name
    optional    string    query    Specifies the resource name.
  --region_id
    optional    string    query    Specifies the region ID.
  --tags
    optional    array    query    Specifies tags.
  --type
    optional    string    query    Specifies the resource type (provider.type).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RMS ListAllResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RMS ListAllResources --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "ep_id": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "region_id": "value",
    "tags": [
      "value1"
    ],
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RMS ListAllResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].id
    string    Specifies the resource ID.
  resources.[N].name
    string    Specifies the resource name.
  resources.[N].provider
    string    Specifies the provider name.
  resources.[N].type
    string    Specifies the resource type.
  resources.[N].region_id
    string    Specifies the region ID.
  resources.[N].project_id
    string    Specifies the project ID in OpenStack.
  resources.[N].project_name
    string    Specifies the project name in OpenStack.
  resources.[N].ep_id
    string    Specifies the enterprise project ID.
  resources.[N].ep_name
    string    Specifies the enterprise project name.
  resources.[N].checksum
    string    Specifies the resource checksum.
  resources.[N].created
    string    Specifies the time when the resource is created.
  resources.[N].updated
    string    Specifies the time when the resource is updated.
  resources.[N].provisioning_state
    string    Specifies the status of the operation that causes the resource change.
  resources.[N].tags.{*}
    string    Specifies the resource tag.
  resources.[N].properties.{*}
    object    Specifies the resource properties.
  page_info.current_count
    integer    Specifies the resource quantity on the current page.
  page_info.next_marker
    string    Specifies the marker value of the next page.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 7,
    "next_marker": "CAESJhIkNGEzNWYxMmYtZjM0NC00YTNkLWE1NDEtZWFjMDBiNDIzMjg1GgTGWJss"
  },
  "resources": [
    {
      "checksum": "6e0271b107b764b19acb235f45c0d852f72104fe1d4b32970686e7eae8e87bf4",
      "created": "2020-02-29T09:39:19Z",
      "ep_id": "0",
      "ep_name": "default",
      "id": "3ccd9191-6a5e-4939-a971-4652db18b370",
      "name": "elb-265a",
      "project_id": "05498e12458025102ff5c0061a584a9f",
      "project_name": "regionid1_region_service",
      "properties": {
        "admin_state_up": true,
        "created_at": "2020-02-29T09:39:19",
        "description": "",
        "enterprise_project_id": "0",
        "id": "3ccd9191-6a5e-4939-a971-4652db18b370",
        "listeners": [
          {
            "id": "37de3be0-1803-43e2-9bb5-243b4b30b771"
          }
        ],
        "name": "elb-265a",
        "operating_status": "ONLINE",
        "pools": [
          {
            "id": "a7ae4e7f-3e97-48ea-bdbc-334684aafac4"
          }
        ],
        "project_id": "05498e12458025102ff5c0061a584a9f",
        "provider": "vlb",
        "provisioning_status": "ACTIVE",
        "tags": [],
        "tenant_id": "05498e12458025102ff5c0061a584a9f",
        "updated_at": "2020-02-29T09:39:19",
        "vip_address": "192.168.1.127",
        "vip_port_id": "5968aa0e-df6a-42c8-adc3-af6acd482163",
        "vip_subnet_id": "4f91dfd8-cc4f-4c84-bbfd-8518e6b60cad"
      },
      "provider": "elb",
      "provisioning_state": "Succeeded",
      "region_id": "regionid1",
      "tags": {},
      "type": "loadbalancers",
      "updated": "2020-02-29T09:39:19Z"
    },
    {
      "checksum": "2fa729ce34155377fe895ebd70e2523632ca34a7310d8a94e00a74b0d4f8ce76",
      "created": "2020-06-10T03:38:42Z",
      "ep_id": "0",
      "ep_name": "default",
      "id": "274698f1-6ae5-4572-b026-edd5e3186343",
      "name": "listener-cfcc",
      "project_id": "39c2af998c334ed6bcbb75b27318f7b5",
      "project_name": "project_name",
      "properties": {
        "admin_state_up": true,
        "connection_limit": -1,
        "created_at": "2020-06-10T03:38:42",
        "default_pool_id": "524996fb-423e-46df-8ba4-cc00fb810cb8",
        "description": "",
        "http2_enable": false,
        "id": "274698f1-6ae5-4572-b026-edd5e3186343",
        "insert_headers": {
          "X-Forwarded-ELB-IP": false,
          "X-Forwarded-Host": true
        },
        "loadbalancers": [
          {
            "id": "eafba5b9-c67f-4f32-a820-4bc48c0474ee"
          }
        ],
        "name": "listener-cfcc",
        "project_id": "39c2af998c334ed6bcbb75b27318f7b5",
        "protocol": "TCP",
        "protocol_port": 80,
        "sni_container_refs": [],
        "tags": [],
        "tenant_id": "39c2af998c334ed6bcbb75b27318f7b5",
        "updated_at": "2020-06-10T03:38:43"
      },
      "provider": "elb",
      "provisioning_state": "Succeeded",
      "region_id": "regionid1",
      "tags": {},
      "type": "listeners",
      "updated": "2020-06-10T03:38:43Z"
    },
    {
      "checksum": "9e7d7a2cf3ff4fafb577fef177db606d41433bf1d9e6246e83ffb4b254ad3fd0",
      "created": "2020-10-26T03:10Z",
      "ep_id": "ecf9bb02-bf2b-447c-bafa-bc4b35c31edf",
      "ep_name": "test",
      "id": "ede7f295-056c-406a-98cf-551d250f8b44",
      "name": "ecs-for-test",
      "project_id": "39c2af998c334ed6bcbb75b27318f7b5",
      "project_name": "project_name",
      "properties": {
        "ExtVolumesAttached": [
          {
            "bootIndex": "0",
            "device": "/dev/vda",
            "id": "7642fc7d-9f0e-4cf6-a43a-3c094d7bf596"
          }
        ],
        "OS-EXT-SRV-ATTR": {
          "host": "regionid1a-pod01.regionid1",
          "hostName": "ecs-for-test",
          "hypervisorHostName": "nova001@7",
          "instanceName": "instance-00117d9e",
          "kernelId": "",
          "launchIndex": 0,
          "ramdiskId": "",
          "reservationId": "r-o0t5i6lx",
          "rootDeviceName": "/dev/vda"
        },
        "OsDcfDiskConfig": "MANUAL",
        "OsExtAz": "regionid1a",
        "OsExtStsPowerState": 1,
        "OsExtStsVmState": "active",
        "OsSrvUsgLaunchedAt": "2020-10-26T03:10:14.000000",
        "accessIpv4": "",
        "accessIpv6": "",
        "addresses": [
          {
            "OsExtIpsMacAddr": "fa:16:3e:45:2e:44",
            "OsExtIpsPortId": "a3dc68fd-bc03-4a48-9fc3-6854a7ada03d",
            "OsExtIpsType": "fixed",
            "addr": "192.168.20.27",
            "version": 4
          },
          {
            "OsExtIpsMacAddr": "fa:16:3e:45:2e:44",
            "OsExtIpsPortId": "a3dc68fd-bc03-4a48-9fc3-6854a7ada03d",
            "OsExtIpsType": "floating",
            "addr": "4.4.4.4",
            "version": 4
          }
        ],
        "configDrive": "",
        "flavor": {
          "disk": "0",
          "id": "Si3.small.1",
          "name": "Si3.small.1",
          "ram": "1024",
          "vcpus": "1"
        },
        "hostId": "3c381dcfc3e628c1a504ad94ba8c4e89081306455273701333f32921",
        "hostName": "ecs-for-test",
        "hostStatus": "UP",
        "locked": false,
        "metadata": {
          "chargingMode": "0",
          "imageName": "test",
          "meteringImageId": "74e96549-a512-44ea-a074-ff69492be31d",
          "meteringImageType": "shared",
          "meteringResourcesPerCode": "si3.small.1.linux",
          "osBit": "64",
          "vpcId": "1dc57489-4ad1-4905-a447-cd42d77b2525"
        },
        "progress": 0,
        "schedulerHints": {},
        "securityGroup": [
          {
            "id": "52d72165-0d36-48ed-bc51-647ab361c796",
            "name": "allow_all"
          }
        ],
        "status": "ACTIVE",
        "userId": "E2mdWyMJxjRLCkyvTLkRtDMldPnwidNC"
      },
      "provider": "ecs",
      "provisioning_state": "Succeeded",
      "region_id": "regionid1",
      "tags": {},
      "type": "cloudservers",
      "updated": "2020-10-26T03:10:29Z"
    },
    {
      "checksum": "1408722b1da04fb609b377646aeac44d405fdf0aced097f5ec7b4e6c581b933a",
      "created": "2019-03-09T09:27:38.340Z",
      "ep_id": "0",
      "ep_name": "default",
      "id": "2954ab42-a61d-4545-8fb7-f3029c827f91",
      "name": "dcs-test",
      "project_id": "2dd15411042d4dd8a708ef86aafebb0c",
      "project_name": "project_name",
      "properties": {
        "capacity": 1,
        "charging_mode": 0,
        "created_at": "2019-03-09T09:27:38.340Z",
        "domainName": "redis-2954ab4-dcs-test",
        "domain_name": "redis-2954ab4-dcs-test.dcs.huaweicloud.com",
        "enable_publicip": false,
        "enable_ssl": false,
        "engine": "Redis",
        "engine_version": "5.0",
        "enterprise_project_id": "0",
        "instance_id": "2954ab42-a61d-4545-8fb7-f3029c827f91",
        "ip": "192.168.1.53",
        "maintain_begin": "02:00:00",
        "maintain_end": "06:00:00",
        "max_memory": 1024,
        "name": "dcs-test",
        "no_password_access": "false",
        "port": 6379,
        "resource_spec_code": "redis.ha.au1.large.1",
        "service_task_id": "",
        "service_upgrade": false,
        "spec_code": "redis.ha.au1.large.1",
        "status": "RUNNING",
        "subnet_id": "08b835de-6c72-493a-84e4-372f13e6c2d8",
        "update_at": "2020-06-07T04:43:04.185Z",
        "used_memory": 2,
        "user_id": "b32870f8945f443d8aeff4825acf695f",
        "user_name": "test",
        "vpc_id": "723e6d68-7bd0-4945-ac44-d083e10df9c4",
        "vpc_name": "vpc-a59a"
      },
      "provider": "dcs",
      "provisioning_state": "Succeeded",
      "region_id": "regionid1",
      "tags": {},
      "type": "redis",
      "updated": "2020-06-07T04:43:04.185Z"
    },
    {
      "checksum": "56afa8b76428f90e9abfbe5cbf33535d8816166114d32eeb119658d6c59eceda",
      "created": "2020-01-04T13:42:37Z",
      "ep_id": "0",
      "ep_name": "default",
      "id": "a6e56d05501944d3b2507ba506a43744",
      "name": "console",
      "project_id": "",
      "project_name": "",
      "properties": {
        "business_type": "WEB",
        "cname": "console",
        "domain_name": "console",
        "domain_status": "offline",
        "modify_time": 1579062181463
      },
      "provider": "cdn",
      "provisioning_state": "Succeeded",
      "region_id": "global",
      "tags": {},
      "type": "domains",
      "updated": "2020-01-15T04:23:01Z"
    },
    {
      "checksum": "e18552532a73fdfef172061a398212e8ab72e7901a092b240f09a9f250b8e0d1",
      "created": "2019-05-21T06:32:52Z",
      "ep_id": "0",
      "ep_name": "default",
      "id": "1aedefa734514d78baf484358b1066f8in01",
      "name": "ecf-cm",
      "project_id": "9e3425927a954ea5a86d78c3e797acec",
      "project_name": "regionid1_region_service",
      "properties": {
        "cpu": "2",
        "createdAt": "2019-05-21T06:32:52Z",
        "dataVip": "9.9.9.9",
        "dataVolumeSizeInGBs": "1000",
        "enableSsl": "1",
        "engineName": "mysql",
        "engineVersion": "5.7.23.5",
        "flavorCode": "rds.mysql.c6.4xlarge.4.ha",
        "haMode": "Ha",
        "instanceStatus": "normal",
        "mem": "8",
        "networkId": "ae261422-51c8-4a26-ba53-cfa4cc7d6690",
        "nodeNum": "2",
        "opsWindow": "10:00-14:00",
        "payMode": "0",
        "port": "3306",
        "securityGroupId": "f6e60b4b-94ca-4d30-9bb2-4ac5366a07e9",
        "userId": "04ef9c3e450026431f35c01f946b49d7",
        "volumeType": "ULTRAHIGH",
        "vpcId": "ccbea875-6268-473e-bf90-e63159394df2"
      },
      "provider": "rds",
      "provisioning_state": "Succeeded",
      "region_id": "regionid1",
      "tags": {},
      "type": "instances",
      "updated": "2020-12-22T13:20:56Z"
    },
    {
      "checksum": "e18552532a73fdfef172061a398212e8ab72e7901a092b240f09a9f250b8e0d1",
      "created": "2019-05-21T06:32:52Z",
      "ep_id": "0",
      "ep_name": "default",
      "id": "7c330b98-87ed-4098-93c7-fc1edc4b6b5a",
      "name": "clouddeploy-2pod-env2_hyp-0002",
      "project_id": "9e3425927a954ea5a86d78c3e797acec",
      "project_name": "regionid1_region_service",
      "properties": {
        "ExtVolumesAttached": [],
        "OS-EXT-SRV-ATTR": {
          "host": "cn-north-4b-pod02.cn-north-4",
          "hostName": "clouddeploy-2pod-env2-hyp-0002",
          "hypervisorHostName": "nova004@2",
          "instanceName": "instance-00034cd1",
          "kernelId": "",
          "launchIndex": 0,
          "ramdiskId": "",
          "reservationId": "r-703tla9e",
          "rootDeviceName": "/dev/vda"
        },
        "OsDcfDiskConfig": "MANUAL",
        "OsExtAz": "cn-north-6b",
        "OsExtStsPowerState": 4,
        "OsExtStsVmState": "stopped",
        "OsSrvUsgLaunchedAt": "2019-09-05T11:07:15.000000",
        "accessIpv4": "",
        "accessIpv6": "",
        "addresses": [
          {
            "OsExtIpsMacAddr": "fa:16:3e:29:23:33",
            "OsExtIpsPortId": "2db3738d-cbbd-4698-906f-c972845cba3a",
            "OsExtIpsType": "fixed",
            "addr": "192.168.1.49",
            "version": 4
          }
        ],
        "configDrive": "",
        "flavor": {
          "disk": "2000",
          "id": "physical.r1.xlarge",
          "name": "physical.r1.xlarge",
          "ram": "262144",
          "vcpus": "64"
        },
        "hostId": "c3499877cccf68446308b59a0efddb6754029a3b6ddbd14dcca07c46",
        "hostName": "clouddeploy-2pod-env2-hyp-0002",
        "hostStatus": "UP",
        "locked": false,
        "metadata": {
          "chargingMode": "1",
          "imageName": "Ubuntu 17.10 aarch64 server 64bit for BareMetal",
          "meteringImageId": "e5065d43-4964-4071-b1ab-b17c70f903cc",
          "meteringImageType": "private",
          "meteringOrderId": "CS20122903366ZKVX",
          "meteringProductId": "00301-215006-0--0",
          "meteringResourcesPerCode": "physical.r1.xlarge.linux",
          "osBit": "64",
          "vpcId": "d7d8f09b-8bfe-4cc5-87a1-99012253ef44"
        },
        "schedulerHints": {},
        "securityGroup": [
          {
            "id": "d7872289-f428-4690-9292-583c12fc8449",
            "name": "default"
          }
        ],
        "status": "SHUTOFF",
        "userId": "183c03ab1281490e8be2e93038a9079c"
      },
      "provider": "bms",
      "provisioning_state": "Succeeded",
      "region_id": "regionid1",
      "tags": {
        "__type_baremetal": ""
      },
      "type": "servers",
      "updated": "2020-12-22T13:20:56Z"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
