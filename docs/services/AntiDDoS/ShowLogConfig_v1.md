# ShowLogConfig

查询全量日志设置

- 云服务：AntiDDoS（AntiDDoS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/antiddos/lts-config`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    required    string    query    企业项目id
```

## 请求示例

```bash
hcloud AntiDDoS ShowLogConfig/v1 --cli-profile=profileName --project_id=value --enterprise_project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  enabled
    boolean    是否开启日志
  lts_id_info.lts_group_id
    string    日志组id
  lts_id_info.lts_attack_stream_id
    string    日志流id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "enabled": true,
  "lts_id_info": {
    "lts_attack_stream_id": "ea9ffec3-6fe4-4884-9dd0-xxxxxxxxxxxx",
    "lts_group_id": "3f664a8c-53bd-4f77-922d-xxxxxxxxxxxx"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
