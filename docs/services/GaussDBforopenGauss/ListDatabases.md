# ListDatabases

查询指定实例中的数据库列表。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/databases`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --instance_id
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
  --limit
    optional    integer    query    每页显示的条目数量,取值范围[1, 100]，默认10。
  --offset
    optional    integer    query    偏移量表示从此偏移量开始查询, offset大于等于0，默认0。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ListDatabases --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ListDatabases --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud GaussDBforopenGauss ListDatabases --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  databases.[N].name
    string    数据库名称。
  databases.[N].owner
    string    数据库所属用户。
  databases.[N].character_set
    string    数据库使用的字符集，例如UTF8。
  databases.[N].collate_set
    string    数据库排序集，例如en_US.UTF-8等。
  databases.[N].size
    string    数据库大小（单位：MB）。
  databases.[N].datctype
    string    数据库使用的字符分类，例如en_US.UTF-8等。
  databases.[N].compatibility_type
    string    数据库兼容的类型，如GaussDB，M。
  total_count
    integer    数据库总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "databases": [
    {
      "character_set": "UTF8",
      "collate_set": "en_US.UTF-8",
      "compatibility_type": "GaussDB",
      "datctype": "en_US.UTF-8",
      "name": "rds-test",
      "owner": "root",
      "size": "14 MB"
    },
    {
      "character_set": "UTF8",
      "collate_set": "en_US.UTF-8",
      "compatibility_type": "GaussDB",
      "datctype": "en_US.UTF-8",
      "name": "testdb1",
      "owner": "root",
      "size": "14 MB"
    },
    {
      "character_set": "UTF8",
      "collate_set": "en_US.UTF-8",
      "compatibility_type": "GaussDB",
      "datctype": "en_US.UTF-8",
      "name": "tt",
      "owner": "root",
      "size": "14 MB"
    }
  ],
  "total_count": 3
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
