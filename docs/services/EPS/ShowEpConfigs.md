# ShowEpConfigs

查询服务配置

- 云服务：EPS（EPS）
- 接口版本：v1
- 请求方式：`GET /v1/enterprise-projects/configs`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud EPS ShowEpConfigs --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  support_item.delete_ep_support
    string    是否支持企业项目删除
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "support_item": {
    "delete_ep_support": false
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
