# ShowLtsConfig

查询日志配置

- 云服务：AAD（AAD）
- 接口版本：v1
- 请求方式：`GET /v1/cnad/config/lts`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --enterprise_project_id
    optional    string    query    企业项目id
```

## 请求示例

```bash
hcloud AAD ShowLtsConfig/v1 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  enabled
    boolean    日志配置开关
  lts_id_info.eps_id
    string    企业项目id
  lts_id_info.region
    string    region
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
    "eps_id": 0,
    "lts_attack_stream_id": "189f7711-bc57-46ff-a69d-17168d95c970",
    "lts_group_id": "9189f77-bc57-46ff-a69d-17168d95c970",
    "region": "cn-test-1"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
