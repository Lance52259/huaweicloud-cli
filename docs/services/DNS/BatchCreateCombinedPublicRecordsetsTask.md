# BatchCreateCombinedPublicRecordsetsTask

提交批量创建公网记录集任务，返回任务ID。

**[公网域名为全局资源，请选择“华北-北京四（cn-north-4）”区域调用。](tag:hws)**
**[公网域名为全局资源，请选择“亚太-新加坡（ap-southeast-3）”区域调用。](tag:hws_hk)**

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`POST /v2.1/operation-task/batch-create-combined-recordset`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --records.[N]
    required    array<string>    body    **参数解释：**
    解析记录的值。不同类型解析记录对应的值的规则不同。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --recordset_name_prefixes.[N]
    required    array<string>    body    **参数解释：**
    主机记录。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --type
    required    string    body    **参数解释：**
    记录集的类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - A：将域名解析到指定的IPv4地址。
    - AAAA：将域名解析到指定的IPv6地址。
    - MX：指定域名对应的邮件服务器。
    - CNAME：将域名解析到另一域名，或者多个域名映射到同一域名上。
    - TXT：用于对域名进行标识和说明。
    - SRV：用于记录某台服务器对外提供了哪些服务。
    - NS：指定域名的权威DNS服务器。
    - CAA：指定为域名颁发HTTPS证书的授权CA机构，仅支持公网域名解析。
    
    **默认取值：**
    不涉及。
  --zone_names.[N]
    required    array<string>    body    **参数解释：**
    托管该记录的域名。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --line
    optional    string    body    **参数解释：**
    解析线路ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    default_view。
  --ttl
    optional    integer    body    **参数解释：**
    解析记录在本地DNS服务器的缓存时间，缓存时间越长更新生效越慢，以秒为单位。
    **约束限制：**
    不涉及。
    **取值范围：**
    1~2147483647。
    **默认取值：**
    300
```

## 请求示例

1. 执行 `hcloud DNS BatchCreateCombinedPublicRecordsetsTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DNS BatchCreateCombinedPublicRecordsetsTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "line": "value",
    "records": [
      {}
    ],
    "recordset_name_prefixes": [
      {}
    ],
    "ttl": 1,
    "type": "value",
    "zone_names": [
      {}
    ]
  }
}
```

```bash
hcloud DNS BatchCreateCombinedPublicRecordsetsTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  task_id
    string    **参数解释：**
    批量操作任务的ID。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "task_id": "97a820bba45f04abba75f9f82525fb11"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
