# UpgradeDbMajorVersion

PostgreSQL数据库升级大版本。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/major-version/upgrade`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --is_change_private_ip
    required    boolean    body    是否将实例内网IP切换到大版本实例
    	true：升级后切换当前实例的内网IP到大版本实例
    false：升级后当前实例的内网IP不变，大版本实例使用新的内网IP
  --target_version
    required    string    body    目标版本。
    高于实例当前的大版本，如当前为12，目标版本需要是13或14。
  --statistics_collection_mode
    optional    string    body    统计信息收集方式。is_change_private_ip为true时必选
    	before_change_private_ip：将实例内网IP切换到大版本实例前收集
    	after_change_private_ip：将实例内网IP切换到大版本实例后收集
```

## 请求示例

1. 执行 `hcloud RDS UpgradeDbMajorVersion --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS UpgradeDbMajorVersion --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "is_change_private_ip": true,
    "statistics_collection_mode": "value",
    "target_version": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS UpgradeDbMajorVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": " 3afe25b7-4523-4d3b-8236-7121be922691"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
