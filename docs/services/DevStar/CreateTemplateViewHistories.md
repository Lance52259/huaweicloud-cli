# CreateTemplateViewHistories

未登录状态下，将用户浏览过的模板缓存在浏览器中，登录时，调用该接口同步模板浏览记录。


- 云服务：DevStar（DevStar）
- 接口版本：v1
- 请求方式：`POST /v1/templates/view-histories`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言类型，缺省值为“zh-cn”。
    
    枚举值：
    - zh-cn：中文
    - en-us：英文
  --platform_source
    required    integer    body    平台来源：
    - 0：codelabs
    - 1：devstar
  --template_ids.[N]
    required    array<string>    body    模板ID列表。
```

## 请求示例

1. 执行 `hcloud DevStar CreateTemplateViewHistories --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DevStar CreateTemplateViewHistories --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "platform_source": 1,
    "template_ids": [
      {}
    ]
  }
}
```

```bash
hcloud DevStar CreateTemplateViewHistories --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  templates.[N].template_id
    string    模板的id。
  templates.[N].template_title
    string    模板的名称。
  count
    integer    我浏览的模板数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 5,
  "templates": [
    {
      "template_id": "174522c0b5894593b08d329e048add93",
      "template_title": "ssl1re22"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DEVSTAR.1001",
  "error_msg": "template_ids：非法参数"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "DEVSTAR.1034",
  "error_msg": "无操作权限"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
