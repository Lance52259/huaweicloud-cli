# ListComponentTemplate

列出组件模板

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/components/{{component_id}}/templates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --component_id
    required    string    path    组件ID
  --workspace_id
    required    string    path    工作空间ID
  --file_type
    optional    string    query    **参数解释**:
    文件类型
    - JVM JVM配置文件类型
    - LOG4J2 Log4j2日志配置文件类型
    - YML YAML配置文件类型
    
    **约束限制**
    不涉及
    **取值范围**:
    - JVM
    - LOG4J2
    - YML 
    
    **默认值**
    不涉及
  --limit
    optional    integer    query    每页数量
  --offset
    optional    integer    query    **参数解释：**
    偏移量
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --sort_dir
    optional    string    query    排序顺序，支持 `ASC` 或 `DESC`。
  --sort_key
    optional    string    query    按照属性排序。
```

## 请求示例

1. 执行 `hcloud SecMaster ListComponentTemplate/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListComponentTemplate/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "component_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "file_type": "value",
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud SecMaster ListComponentTemplate/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    组件模板数量
  records.[N].component_id
    string    组件id.
  records.[N].component_name
    string    组件名称
  records.[N].file_name
    string    文件名称
  records.[N].file_path
    string    文件路径
  records.[N].file_type
    string    **参数解释**:
    文件类型
    - JVM JVM配置文件类型
    - LOG4J2 Log4j2日志配置文件类型
    - YML YAML配置文件类型
    
    **约束限制**
    不涉及
    **取值范围**:
    - JVM
    - LOG4J2
    - YML 
    
    **默认值**
    不涉及
  records.[N].param
    string    参数
  records.[N].version
    string    版本
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "records": [
    {
      "component_id": "1603635xxx1444",
      "component_name": "logstash",
      "file_name": "log4j2.properties",
      "file_type": "LOG4J2",
      "param": "{\"a.type\": \"Console\",\"a.name\": \"json_console_slowlog\"}",
      "version": "1.0.0"
    },
    {
      "component_id": "1603635xxx1444",
      "component_name": "logstash",
      "file_name": "jvm.options",
      "file_type": "JVM",
      "param": "{\"-Xms\": \"2048M\"}",
      "version": "1.0.0"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
