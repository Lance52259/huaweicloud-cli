# UpdateFirewall

更新网络ACL。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`PUT /v1/firewalls/{{firewall_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --firewall_id
    required    string    path    网络ACL ID
  --firewall.name
    required    string    body    网络ACL名称。更新时name不能为空。
    
    中文字符、字母、数字、中划线和下划线组成，长度为1~64个字符
  --firewall.admin_state_up
    optional    boolean    body    网络ACL的使能开关。
    
    取值范围：true（开启），false（关闭）
  --firewall.description
    optional    string    body    网络ACL描述。
  --firewall.subnets.[N].id
    optional    string    body    子网ID。
  --firewall.subnets.[N].vpc_id
    optional    string    body    虚拟私有云ID。
```

## 请求示例

1. 执行 `hcloud IEC UpdateFirewall --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEC UpdateFirewall --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "firewall": {
      "admin_state_up": true,
      "description": "value",
      "name": "value",
      "subnets": [
        {
          "id": "value",
          "vpc_id": "value"
        }
      ]
    }
  },
  "path": {
    "firewall_id": "value"
  }
}
```

```bash
hcloud IEC UpdateFirewall --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  firewall.id
    string    网络ACL ID
  firewall.status
    string    网络ACL状态。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "firewall": {
    "id": "ce1ce0c8-d714-11ea-a863-fa16408859a1",
    "status": "INACTIVE"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
