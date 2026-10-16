# ShowComponent

该接口用于查询组件详情。

- 云服务：AOM（AOM）
- 接口版本：v3
- 请求方式：`GET /v1/components/{{component_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --component_id
    required    string    path    组件id
```

## 请求示例

```bash
hcloud AOM ShowComponent/v3 --cli-profile=profileName --component_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  aom_id
    string    aomId
  app_id
    string    应用id
  create_time
    string    创建时间
  creator
    string    创建者
  description
    string    描述
  id
    string    组件Id
  modified_time
    string    修改时间
  modifier
    string    修改者
  name
    string    组件名称
  register_type
    string    注册方式
  sub_app_id
    string    子应用id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "aom_id": null,
  "app_id": "9616a75c75af4bcdacf38d77ff72a88e",
  "create_time": "2023-02-03 10:47:38",
  "creator": "xxx",
  "description": null,
  "id": "28c600be47374b9697404b0f58263d1c",
  "modified_time": "2023-02-03 10:47:38",
  "modifier": "xxx",
  "name": "component1",
  "register_type": "API",
  "sub_app_id": null
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
