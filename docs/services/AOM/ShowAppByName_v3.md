# ShowAppByName

该接口用于查询应用详情。

- 云服务：AOM（AOM）
- 接口版本：v3
- 请求方式：`GET /v1/applications`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --display_name
    optional    string    query    实体的显示名称；字符集长度2-64，仅支持字符集：中文字符、英文字母、数字、下划线、中划线、点；应用唯一标识与显示名称至少填写其一
  --name
    optional    string    query    应用唯一标识;字符集长度2-64，仅支持字符集：英文字母、数字、下划线、中划线、点；应用唯一标识与显示名称至少填写其一
```

## 请求示例

```bash
hcloud AOM ShowAppByName/v3 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  aom_id
    string    aomId，如果为空则不显示
  app_id
    string    应用ID
  create_time
    string    创建时间
  creator
    string    创建人
  description
    string    描述
  display_name
    string    应用名称
  eps_id
    string    企业项目id
  modified_time
    string    修改时间
  modifier
    string    修改人
  name
    string    唯一标识
  register_type
    string    注册方式
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_id": "9616a75c75af4bcdacf38d77ff72a88e",
  "create_time": "2023-02-03 10:35:00",
  "creator": "xxx",
  "description": "应用信息",
  "display_name": "exampleSW12",
  "eps_id": "0",
  "modified_time": "2023-02-03 10:41:49",
  "modifier": "xxx",
  "name": "exampleSW12",
  "register_type": "API"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
