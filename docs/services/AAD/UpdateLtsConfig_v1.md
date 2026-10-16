# UpdateLtsConfig

设置日志配置

- 云服务：AAD（AAD）
- 接口版本：v1
- 请求方式：`PUT /v1/cnad/config/lts`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --enterprise_project_id
    required    string    query    企业项目id
  --enabled
    required    boolean    body    日志配置开关
  --lts_id_info.eps_id
    optional    string    body    企业项目id
  --lts_id_info.lts_attack_stream_id
    optional    string    body    日志流id
  --lts_id_info.lts_group_id
    optional    string    body    日志组id
  --lts_id_info.region
    optional    string    body    region
```

## 请求示例

1. 执行 `hcloud AAD UpdateLtsConfig/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AAD UpdateLtsConfig/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "enabled": true,
    "lts_id_info": {
      "eps_id": "value",
      "lts_attack_stream_id": "value",
      "lts_group_id": "value",
      "region": "value"
    }
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud AAD UpdateLtsConfig/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
