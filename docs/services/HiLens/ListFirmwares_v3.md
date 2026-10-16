# ListFirmwares

查看指定固件历史版本信息

- 云服务：HiLens（HiLens）
- 接口版本：v3
- 请求方式：`GET /v3/ai-mgr/firmwares`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --device_type
    required    string    query    固件适用设备类型
  --arch
    optional    string    query    边缘节点架构
  --limit
    optional    integer    query    每页显示的条目数量，取值范围1~100，默认为100
  --offset
    optional    integer    query    查询的起始位置，取值范围为非负整数，默认为0
  --os_name
    optional    string    query    边缘设备操作系统名称
  --os_version
    optional    string    query    边缘设备操作系统版本
```

## 请求示例

1. 执行 `hcloud HiLens ListFirmwares/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HiLens ListFirmwares/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "arch": "value",
    "device_type": "value",
    "limit": 1,
    "offset": 1,
    "os_name": "value",
    "os_version": "value"
  }
}
```

```bash
hcloud HiLens ListFirmwares/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    固件数
  firmwares.[N].id
    string    固件id
  firmwares.[N].name
    string    固件名称
  firmwares.[N].description
    string    固件描述
  firmwares.[N].version
    string    固件版本
  firmwares.[N].version_type
    string    固件版本类型
  firmwares.[N].expire_time
    string    固件到期时间
  firmwares.[N].firmware_whitelist.[N]
    array<string>    固件白名单
  firmwares.[N].type
    string    固件类型
  firmwares.[N].series
    string    产品系列
  firmwares.[N].device_type
    string    固件适用设备类型
  firmwares.[N].arch
    string    边缘节点架构
  firmwares.[N].os_name
    string    边缘设备操作系统名称
  firmwares.[N].os_type
    string    边缘节点操作系统类型
  firmwares.[N].os_version
    string    边缘设备操作系统版本
  firmwares.[N].size
    integer    当前固件大小(单位:byte)
  firmwares.[N].create_time
    integer    创建时间毫秒数
  firmwares.[N].update_time
    integer    更新时间毫秒数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "firmwares": [
    {
      "arch": "aarch64",
      "create_time": 1627302463397,
      "description": "firmware description.",
      "device_type": "Atlas 500",
      "id": "a91e80c5f3174a6ba8b07b1bd5b0f01a",
      "name": "HiLens_Device_Agent",
      "os_name": "Linux",
      "os_type": "Linux",
      "os_version": "#1 SMP Mon Mar 16 00:02:15 UTC 2020",
      "series": "Atlas",
      "size": 46301864,
      "type": "incremental",
      "update_time": 1627302463397,
      "version": "1.0.0"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
