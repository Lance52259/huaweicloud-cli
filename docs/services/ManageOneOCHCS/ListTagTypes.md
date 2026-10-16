# ListTagTypes

查询运维侧全量标签类型。


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/cmdbtag/v1/tagtypes`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --isDefault
    optional    string    query    是否是预置类型，值为true或false。
  --name
    optional    string    query    标签的key。
  --resourceType
    optional    string    query    资源类型。
```

## 请求示例

```bash
hcloud ManageOneOCHCS ListTagTypes --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "datas": [
    {
      "columns": {
        "value1": "owner",
        "value2": "Phone No.",
        "value3": "email"
      },
      "id": "123",
      "isDefault": false,
      "key": "key1"
    }
  ],
  "errorMsg": null,
  "retCode": "00000000"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
