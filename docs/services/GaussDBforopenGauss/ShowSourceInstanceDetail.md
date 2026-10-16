# ShowSourceInstanceDetail

根据时间点或者备份文件查询原实例信息。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3.1/{{project_id}}/instance-snapshot`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
      - zh-cn
      - en-us
    
    **默认取值**:
    en-us
  --backup_id
    optional    string    query    备份ID。
    
    (backup_id为一组)
    
    备份ID不为空时，可以不需要实例ID和时间戳。
  --instance_id
    optional    string    query    原实例ID。
    
    (instance_id 、restore_time为一组)
  --restore_time
    optional    string    query    UNIX时间戳格式，单位是毫秒，时区是UTC，某时间点实例的信息。
    
    (instance_id 、restore_time为一组)
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ShowSourceInstanceDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ShowSourceInstanceDetail --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "backup_id": "value",
    "instance_id": "value",
    "restore_time": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ShowSourceInstanceDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  cluster_mode
    string    实例部署形态。集中式Ha(主备)、分布式Independent(独立部署)。
  instance_mode
    string    实例模型，企业版enterprise，标准版standard，基础版basic。
  data_volume_size
    string    磁盘大小，单位：GB。
  solution
    string    解决方案模板类型。集中式Ha一般用triset，分布式Independent一般为空或者默认hws。
    
    描述如下：
    
    triset：高可用(1主2备)
    
    hws：默认。
  node_num
    integer    节点数量。
  coordinator_num
    integer    协调节点数量。
  sharding_num
    integer    分片数量。
  replica_num
    integer    副本数量。
  engine_version
    string    引擎版本。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cluster_mode": "Ha",
  "coordinator_num": 0,
  "data_volume_size": "200",
  "engine_version": "V2.0-2.2.90",
  "instance_mode": "enterprise",
  "node_num": 3,
  "replica_num": 3,
  "sharding_num": 3,
  "solution": "triset"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
