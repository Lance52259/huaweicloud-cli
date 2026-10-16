# ListVDCSOfApplication

查询当前用户有权限的应用下的VDC列表.

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/application/v5.0/applications/user/vdcs`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --page_no
    optional    string    query    分页查询的起始位置，1~1000
  --page_size
    optional    string    query    分页查询，每页查询数据条数的最大值，1~100
```

## 请求示例

```bash
hcloud ManageOneSCHCS ListVDCSOfApplication --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total": 1,
  "vdcs": [
    {
      "id": "9018fee7-bdb0-488f-8572-281bad5abfeb",
      "name": "xxxxxx"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
