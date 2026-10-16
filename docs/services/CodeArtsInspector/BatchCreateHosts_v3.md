# BatchCreateHosts

批量创建租户的主机资产

- 云服务：CodeArtsInspector（CodeArtsInspector）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/hostscan/hosts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --hosts.[N].ip
    required    string    body    主机IP
  --hosts.[N].name
    required    string    body    主机名称
  --hosts.[N].os_type
    required    string    body    操作系统类型:
    * linux
    * windows
  --hosts.[N].group_id
    optional    string    body    主机组id
  --hosts.[N].jumper_server_id
    optional    string    body    linux跳板机信息ID
  --hosts.[N].smb_credential_id
    optional    string    body    windows主机smb授权登录信息ID
  --hosts.[N].ssh_credential_id
    optional    string    body    linux主机ssh授权登录信息ID
```

## 请求示例

1. 执行 `hcloud CodeArtsInspector BatchCreateHosts/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsInspector BatchCreateHosts/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "hosts": [
      {
        "group_id": "value",
        "ip": "value",
        "jumper_server_id": "value",
        "name": "value",
        "os_type": "value",
        "smb_credential_id": "value",
        "ssh_credential_id": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CodeArtsInspector BatchCreateHosts/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  items.[N]
    array<string>    创建的主机列表
  total
    integer    主机总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "group_id": "63503a5a20cb440fba17b4d14a13e666",
      "id": "6704f2e83cac4a618046051802e856af",
      "ip": "10.90.2.190",
      "jumper_server_id": "b22f51d539994e76a325d388e51b9783",
      "name": "密钥test190",
      "os_type": "linux",
      "smb_credential_id": "",
      "ssh_credential_id": "63503a5a20cb440fba17b4d14a13e203"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
