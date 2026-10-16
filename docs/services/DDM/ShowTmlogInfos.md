# ShowTmlogInfos

查询TMLOG信息
TMLOG记录XA事务信息，用以支持事务恢复

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/tmlogs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in09，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --limit
    optional    integer    query    参数解释：
    
    查询记录数。
    
    约束限制：
    
    不涉及。
    
    取值范围：
    
    大于0且小于等于128。
    
    默认取值：
    
    默认值是10。
  --offset
    optional    integer    query    参数解释：
    
    索引位置，偏移量。
    
    约束限制：
    
    不涉及。
    
    取值范围：
    
    大于等于0。
    
    默认取值：
    
    默认值是0。
```

## 请求示例

```bash
hcloud DDM ShowTmlogInfos --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tmlogs.[N].node_id
    string    节点ID
  tmlogs.[N].file_list.[N]
    array<string>    压缩文件列表
  tmlogs.[N].tmlog_size
    number    TMLOG文件大小单位（MB）。
  total
    integer    查询到TMLOG的节点总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tmlogs": [
    {
      "file_list": [],
      "node_id": "d768e14643xxxxxxxxxxxxxx692dcfa5no09",
      "tmlog_size": 0
    },
    {
      "file_list": [],
      "node_id": "3422de7fc5xxxxxxxxxxxxxxd9a7f675no09",
      "tmlog_size": 0
    }
  ],
  "total": 2
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200412",
  "error_msg": "Server failure."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
