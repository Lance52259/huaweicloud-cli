# ShowDDos

查询配置的Anti-DDoS防护策略，用户可以查询指定EIP的Anti-DDoS防护策略。

- 云服务：AntiDDoS（AntiDDoS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/antiddos/{{floating_ip_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --floating_ip_id
    required    string    path    用户EIP对应的ID
  --ip
    optional    string    query    用户EIP
```

## 请求示例

```bash
hcloud AntiDDoS ShowDDos/v1 --cli-profile=profileName --project_id=value --floating_ip_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  enable_L7
    boolean    是否开启L7层防护，固定值为fasle
  traffic_pos_id
    integer    流量分段ID，取值范围：1：10M;2：30M;3：50M;4：70M;5：100M;6：150M;7：200M;8：250M;9：300M;10：500M;11：800M;88：1000M;99：默认防护。
  http_request_pos_id
    integer    HTTP请求数分段ID，固定值为1
  cleaning_access_pos_id
    integer    清洗时访问限制分段ID，取值范围：1：10M;2：30M;3：50M;4：70M;5：100M;6：150M;7：200M;8：250M;9：300M;10：500M;11：800M;88：1000M;99：默认防护。
  app_type_id
    integer    应用类型ID，固定值为0
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_type_id": 1,
  "cleaning_access_pos_id": 8,
  "enable_L7": false,
  "http_request_pos_id": 8,
  "traffic_pos_id": 8
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
