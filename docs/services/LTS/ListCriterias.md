# ListCriterias

获取快速查询

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/groups/{{group_id}}/topics/{{topic_id}}/search-criterias`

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
  --search_type
    optional    string    query    原始日志：ORIGINALLOG
    可视化日志: VISUALIZATION
```

## 请求示例

```bash
hcloud LTS ListCriterias --cli-profile=profileName --project_id=value --group_id=value --topic_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 204）

```json
{
  "search_criterias": [
    {
      "criteria": "content : 1234567891234567891234567891234567891234567891234567891234567894",
      "id": "0eb379f5-f847-4d25-ba89-05967bf1bae3",
      "name": "创建数字",
      "search_type": "ORIGINALLOG"
    }
  ]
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
  "error_code": "LTS.0203",
  "error_msg": "Internal Server Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
