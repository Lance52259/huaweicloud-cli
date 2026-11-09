# UpdateAzByInstanceType

该接口通过指定节点类型切换AZ。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/inst-type/{{inst_type}}/azmigrate`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CSS UpdateAzByInstanceType/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS UpdateAzByInstanceType/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "agency": "css-test-agency",
    "indices_backup_check": true,
    "migrate_type": "multi_az_change",
    "source_az": "cn-north-4c",
    "target_az": "cn-north-4a,cn-north-4c"
  },
  "path": {
    "cluster_id": "value",
    "inst_type": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CSS UpdateAzByInstanceType/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
