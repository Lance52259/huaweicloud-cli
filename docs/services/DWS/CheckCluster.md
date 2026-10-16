# CheckCluster

创建集群前预检查，提前识别子网不足、配额不足等问题，避免发起创建集群请求后创建失败。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/cluster-precheck`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster.availability_zones.[N]
    required    array<string>    body    **参数解释**：
    可用区列表。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --cluster.datastore_version
    required    string    body    **参数解释**：
    集群版本。选择的版本必须是该规格支持的版本。
    **约束限制**：
    不涉及。
    **取值范围**：
    支持的版本范围可以通过 [查询规格信息](ListNodeTypes.xml) 接口查询规格支持的版本进而确定。
    **默认取值**：
    不涉及。
  --cluster.flavor
    required    string    body    **参数解释**：
    集群规格名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --cluster.num_node
    required    integer    body    **参数解释**：
    实例节点个数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --cluster.subnet_id
    required    string    body    **参数解释**：
    集群子网ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --cluster.vpc_id
    required    string    body    **参数解释**：
    集群虚拟私有云ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --cluster.cross_spec_restore
    optional    string    body    **参数解释**：
    跨规格恢复信息。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    null
  --cluster.db_name
    optional    string    body    **参数解释**：
    管理员用户。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    dbadmin
  --cluster.db_password
    optional    string    body    **参数解释**：
    管理员密码。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --cluster.db_port
    optional    string    body    **参数解释**：
    数据库端口。
    **约束限制**：
    不涉及。
    **取值范围**：
    8000~30000
    **默认取值**：
    8000
  --cluster.dss_pool_id
    optional    string    body    **参数解释**：
    存储池ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    null
  --cluster.enterprise_project_id
    optional    string    body    **参数解释**：
    企业项目ID，对集群指定企业项目。如果未指定，则使用默认企业项目“default”的ID，即0。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    0
  --cluster.name
    optional    string    body    **参数解释**：
    集群名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --cluster.num_cn
    optional    integer    body    **参数解释**：
    cn节点数量。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --cluster.old_cluster_hostname
    optional    string    body    **参数解释**：
    旧主机名。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    null
  --cluster.public_ip.eip_id
    optional    string    body    **参数解释**：
    弹性IP的ID
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --cluster.public_ip.public_bind_type
    optional    string    body    **参数解释**：
    弹性IP绑定类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - auto_assign：自动绑定
    - not_use：暂未使用
    - bind_existing ：使用已有
    
    **默认取值**：
    不涉及。
  --cluster.restore_point.back_ref
    optional    string    body    **参数解释**：
    快照ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --cluster.restore_point.cluster_id
    optional    string    body    **参数解释**：
    原始集群ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --cluster.restore_point.restore_time
    optional    integer    body    **参数解释**：
    恢复时间。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --cluster.security_group_id
    optional    string    body    **参数解释**：
    安全组ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --cluster.tag_list.[N].key
    optional    string    body    **参数解释**：
    标签的键。
    **约束限制**：
    不涉及。
    **取值范围**：
    - 输入标签键的最大长度为128个unicode字符，不能为空字符串，且首尾字符不能为空格；
    - 不能包含“=”,“*”,“<”,“>”,“\\”,“,”,“|”,“/”；
    - 只能包含大写字母（A-Z）、小写字母（a-z）、数字（0-9）和特殊字符（中划线-、下划线_）以及中文字符；
    
    **默认取值**：
    不涉及。
  --cluster.tag_list.[N].value
    optional    string    body    **参数解释**：
    标签的值。
    **约束限制**：
    不涉及。
    **取值范围**：
    - 输入标签值的最大长度为256个字符，首尾字符不能为空格，可以为空字符串。
    - 不能包含“=”,“*”,“<”,“>”,“\\”,“,”,“|”,“/”。
    - 只能包含大写字母（A-Z）、小写字母（a-z）、数字（0-9）和特殊字符（中划线-、下划线_）以及中文字符。
    
    **默认取值**：
    不涉及。
  --cluster.volume.capacity
    optional    integer    body    **参数解释**：
    磁盘容量，单位：GB。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --cluster.volume.iops
    optional    integer    body    **参数解释**：
    ESSD2磁盘IOPS值。
     **约束限制**：
    仅磁盘类型为ESSD2时必填。
    **取值范围**：
    100~256000
    **默认取值**：
    不涉及。
  --cluster.volume.volume
    optional    string    body    **参数解释**：
    磁盘名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    - SSD：超高IO
    - SAS：高IO
    - SATA：普通IO
    
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud DWS CheckCluster --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS CheckCluster --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cluster": {
      "availability_zones": [
        {}
      ],
      "cross_spec_restore": "value",
      "datastore_version": "value",
      "db_name": "value",
      "db_password": "value",
      "db_port": "value",
      "dss_pool_id": "value",
      "enterprise_project_id": "value",
      "flavor": "value",
      "name": "value",
      "num_cn": 1,
      "num_node": 1,
      "old_cluster_hostname": "value",
      "public_ip": {
        "eip_id": "value",
        "public_bind_type": "value"
      },
      "restore_point": {
        "back_ref": "value",
        "cluster_id": "value",
        "restore_time": 1
      },
      "security_group_id": "value",
      "subnet_id": "value",
      "tag_list": [
        {
          "key": "value",
          "value": "value"
        }
      ],
      "volume": {
        "capacity": 1,
        "iops": 1,
        "volume": "value"
      },
      "vpc_id": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DWS CheckCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    object    **参数解释**：
    请求成功时的空白响应。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
