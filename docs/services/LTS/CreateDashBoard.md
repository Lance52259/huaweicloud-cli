# CreateDashBoard

创建仪表盘

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/dashboard`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --title
    required    string    body    仪表盘名称
  --group_name
    optional    string    body    仪表盘分组名称
```

## 请求示例

```bash
hcloud LTS CreateDashBoard --cli-profile=profileName --project_id=value --title=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "charts": [],
  "filters": [],
  "group_name": "",
  "id": "2bf23310-83c2-4962-898f-79ebd057a256",
  "last_update_time": 1669637866189,
  "project_id": "2a473356cca5487f8373be891bffc1cf",
  "title": "test",
  "useSystemTemplate": false
}
```
### 错误响应示例（HTTP 400）

```json
{
  "message": {
    "code": "LTS.0736",
    "details": "The number of log dashboards exceeds the maximum"
  }
}
```
### 错误响应示例（HTTP 500）

```json
{
  "message": {
    "code": "LTS.0203",
    "details": "Internal Server Error"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
