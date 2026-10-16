# CreateSearchCriterias

添加快速查询

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/groups/{{group_id}}/topics/{{topic_id}}/search-criterias`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group_id
    required    string    path    租户想查询的日志流所在的日志组的groupid，一般为36位字符串。
    
    缺省值：None
    
    最小长度：36
    
    最大长度：36
  --topic_id
    required    string    path    日志流id
  --criteria
    required    string    body    快速查询字段
  --name
    required    string    body    创建快速查询名称
  --search_type
    required    string    body    查询类型 原始日志：ORIGINALLOG
    可视化日志: VISUALIZATION
  --eps_id
    optional    string    body    企业项目id
```

## 请求示例

1. 执行 `hcloud LTS CreateSearchCriterias --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS CreateSearchCriterias --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "criteria": "value",
    "eps_id": "value",
    "name": "value",
    "search_type": "value"
  },
  "path": {
    "group_id": "value",
    "project_id": "value",
    "topic_id": "value"
  }
}
```

```bash
hcloud LTS CreateSearchCriterias --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "0eb379f5-f847-4d25-ba89-05967bf1bae3"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "message": {
    "code": "LTS.0208",
    "details": "The log stream does not existed"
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
