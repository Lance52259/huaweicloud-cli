# ListCloudPhoneServerModels

查询云手机服务器的规格列表。

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cloud-phone/server-models`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页返回的服务器规格个数。取值范围：1~100（默认值为100），一般设置为10、20、50。
  --marker
    optional    string    query    分页标记。
  --product_type
    optional    integer    query    产品类型。
    - 0：云手机
    - 1：云手游
```

## 请求示例

```bash
hcloud CPH ListCloudPhoneServerModels --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  server_models.[N].server_model_name
    string    云手机服务器的规格名称，不超过64字节。
  server_models.[N].server_type
    string    云手机服务器的型号，如Hi1616。不超过32字节。
  server_models.[N].cpu
    integer    云手机服务器的CPU核数。
  server_models.[N].memory
    integer    云手机服务器的内存大小，单位G。
  server_models.[N].extend_spec.cpu
    string    云手机服务器cpu类型。
  server_models.[N].extend_spec.memory
    string    云手机服务器内存类型。
  server_models.[N].extend_spec.disk
    string    云手机服务器磁盘类型。
  server_models.[N].extend_spec.network_interface
    string    云手机服务器网络类型。
  server_models.[N].extend_spec.gpu
    string    云手机服务器gpu类型。
  server_models.[N].extend_spec.bms_flavor
    string    云手机服务器bms规格。
  server_models.[N].extend_spec.gpu_count
    integer    云手机服务器gpu数量。
  server_models.[N].extend_spec.numa_count
    integer    云手机服务器numa数量。
  server_models.[N].extend_spec.os_volume.size
    integer    操作系统盘大小
  server_models.[N].extend_spec.os_volume.volume_type
    string    操作系统盘类型
  server_models.[N].disk_max_num
    integer    云手机服务器最大挂载磁盘数量。值为0时表示该机型磁盘为本地盘。
  server_models.[N].product_type
    integer    产品类型。
    - 0：云手机
    - 1：云手游
  server_models.[N].free_size
    integer    服务器磁盘的免费配额，单位G。
  page_info.next_marker
    string    返回下一页查询marker地址。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "next_marker": "string"
  },
  "request_id": "4d4aefaa7b1d4a2bb5637e9d5631342f",
  "server_models": [
    {
      "cpu": 64,
      "extend_spec": {
        "bms_flavor": "physical.rg1.xlarge.cph.ondemand",
        "cpu": "Hi1616(2*32Core*2.4GHz)",
        "disk": "2*1.2T SAS + 800G SSD",
        "gpu": "3*WX5100",
        "gpu_count": 3,
        "memory": "DDR4 RAM",
        "network_interface": "2 x 2*10GE",
        "numa_count": 4
      },
      "free_size": 0,
      "memory": 256,
      "product_type": 0,
      "server_model_name": "physical.rx1.xlarge",
      "server_type": "Hi1616"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
