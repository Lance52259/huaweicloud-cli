# CreatePostgresqlDatabase

在指定实例中创建数据库。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST 02 /v3/{{project_id}}/instances/{{instance_id}}/database`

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
    required    string    path    实例ID。
  --name
    required    string    body    数据库名称。
    
    数据库名称长度可在1～63个字符之间，由字母、数字、或下划线组成，不能包含其他特殊字符，不能以“pg”和数字开头，且不能和RDS for PostgreSQL模板库重名。
    
    RDS for PostgreSQL模板库包括postgres， template0 ，template1。
  --character_set
    optional    string    body    数据库字符集。默认UTF8。
  --comment
    optional    string    body    数据库备注。
    取值范围：长度1~512个字符。
  --is_revoke_public_privilege
    optional    boolean    body    是否回收public schema的PUBLIC CREATE权限。
    true，表示回收该权限。
    false，表示不回收该权限。
    缺省时默认是false。
  --lc_collate
    optional    string    body    数据库排序集。默认en_US.UTF-8。
    
    - 须知：
    不同的排序规则下，相同字符串的比较其结果可能是不同的。
    例如，在en_US.utf8下， select 'a'>'A';执行结果为false，但在'C'下，select 'a'>'A';结果为true。如果数据库从“O”迁移到PostgreSQL，数据库排序集需使用'C'才能得到一致的预期。支持的排序规则可以查询系统表 pg_collation。
  --lc_ctype
    optional    string    body    数据库分类集。默认en_US.UTF-8。
  --owner
    optional    string    body    数据库所属用户，缺省时默认是root，不能和系统用户重名，且必须是已存在的用户。
    
    系统用户包括“rdsAdmin”,“ rdsMetric”, “rdsBackup”, “rdsRepl”,“ rdsProxy”, “rdsDdm”。
  --template
    optional    string    body    数据库模板名称，可选值template0，template1。默认template1。
```

## 请求示例

1. 执行 `hcloud RDS CreatePostgresqlDatabase --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS CreatePostgresqlDatabase --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "character_set": "value",
    "comment": "value",
    "is_revoke_public_privilege": true,
    "lc_collate": "value",
    "lc_ctype": "value",
    "name": "value",
    "owner": "value",
    "template": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS CreatePostgresqlDatabase --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resp": "successful"
}
```
### 错误响应示例（HTTP default）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
