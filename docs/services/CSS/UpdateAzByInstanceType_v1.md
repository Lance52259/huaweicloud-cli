# UpdateAzByInstanceType

该接口通过指定节点类型切换AZ。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/inst-type/{{inst_type}}/azmigrate`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    待切换AZ的集群ID。
  --inst_type
    required    string    path    待切换AZ的节点类型。支持:
    - all：所有节点类型。
    - ess： 数据节点。
    - ess-cold: 冷数据节点。
    - ess-client: Client节点。
    - ess-master: Master节点。
  --agency
    required    string    body    委托名称，委托给CSS，允许CSS调用您的其他云服务。
  --migrate_type
    required    string    body    AZ迁移方式：
    - multi_az_change：高可用改造。
    - az_migrate： AZ平移
  --source_az
    required    string    body    节点当前所在AZ。
  --target_az
    required    string    body    期望节点最终分布AZ。
  --indices_backup_check
    optional    boolean    body    是否进行全量索引快照备份检测。
    true：进行全量索引快照备份检测。
    false：不进行全量索引快照备份检测。
```

## 请求示例

1. 执行 `hcloud CSS UpdateAzByInstanceType/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS UpdateAzByInstanceType/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agency": "value",
    "indices_backup_check": true,
    "migrate_type": "value",
    "source_az": "value",
    "target_az": "value"
  },
  "path": {
    "cluster_id": "value",
    "inst_type": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CSS UpdateAzByInstanceType/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
