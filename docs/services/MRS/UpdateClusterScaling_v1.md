# UpdateClusterScaling

创建集群后，扩容/缩容集群Core节点或者Task节点。MRS集群创建成功后不支持调整Master节点数量，即不支持扩缩容Master节点。该接口不兼容Sahara。
处于running状态的集群才允许扩容/缩容，其他状态则不允许扩容/缩容。 集群状态和集群ID可参考[查询集群列表](https://support.huaweicloud.com/api-mrs/ListClusters.html)接口获取。 本章节的接口只支持流式集群、分析集群和混合集群，不支持自定义集群。

- 云服务：MRS（MRS）
- 接口版本：v1
- 请求方式：`PUT /v1.1/{{project_id}}/cluster_infos/{{cluster_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID。获取方法，请参见[获取集群ID](https://support.huaweicloud.com/api-mrs/mrs_02_9001.html)。
  --parameters.instances
    required    integer    body    扩容或缩容的节点数。
    
    - 扩容时的最大节点数为（500 - 集群Core/Task节点数）。例如，当前集群Core节点数为3，此处扩容的节点数必须小于等于497。
    
       Core和Task节点总数最大值为500，如果用户需要的Core/Task节点数大于500，可以联系技术支持人员或者调用后台接口修改数据库。
    
    
    - 缩容时Core节点数大于3或者Task节点数大于0可以进行节点删除。例如，当前集群Core节点和Task节点数均为5，Core节点可缩容的节点数为2（5减去3），Task节点可缩容节点数为小于等于5。
  --parameters.node_id
    required    string    body    扩容/缩容时新增或者减少节点的ID标识,参数值固定为node_orderadd。
  --parameters.scale_type
    required    string    body    - scale_in：缩容
    - scale_out：扩容
  --parameters.node_group
    optional    string    body    扩容或缩容的节点组。
    - 如果node_group为core_node_default_group，表示Core节点组。
    - 如果node_group为task_node_default_group，表示Task节点组。
    
    该字段可以为空，为空时，系统默认值为core_node_default_group。
  --parameters.order_id
    optional    string    body    扩容/缩容时系统获取的订单号，用户不需要配置。
  --parameters.scale_without_start
    optional    boolean    body    扩容后是否启动扩容节点上的组件。
    
    - true：扩容后不启动组件。
    - false：扩容后启动组件。
  --parameters.server_ids.[N]
    optional    array<string>    body    缩容Task节点时指定待删除Task节点的ID列表。
    
    - 当scale_type为扩容时，该参数不生效。
    - 当scale_type为缩容且该参数不为空时，删除指定的Task节点。
    - 当scale_type为缩容且server_ids为空时，按照系统规则自动选择删除Task节点。
  --parameters.skip_bootstrap_scripts
    optional    string    body    是否跳过引导操作，默认为false，即执行引导操作。
    仅在创建集群时配置了引导操作且扩容时有意义，表示扩容时是否在新增节点上执行创建集群时指定的引导操作。
  --parameters.task_node_info.data_volume_count
    optional    integer    body    Task节点数据磁盘存储数目，取值范围：0～20。
  --parameters.task_node_info.data_volume_size
    optional    integer    body    Task节点数据磁盘存储大小。
    
    取值范围：100GB～32000GB，传值只需填数字，不需要带单位GB。
  --parameters.task_node_info.data_volume_type
    optional    string    body    Task节点数据磁盘存储类别，目前支持SATA、SAS和SSD。
    - SATA：普通IO
    - SAS：高IO
    - SSD：超高IO
    - GPSSD：通用型SSD
  --parameters.task_node_info.node_size
    optional    string    body    Task节点的实例规格，例如：c3.4xlarge.2.linux.bigdata。实例规格详细说明请参见[MRS所使用的弹性云服务器规格](https://support.huaweicloud.com/api-mrs/mrs_01_9006.html)和[MRS所使用的裸金属服务器规格](https://support.huaweicloud.com/api-mrs/mrs_01_9001.html)。 该参数建议从MRS控制台的集群创建页面获取对应区域对应版本所支持的规格。
  --plan_id
    optional    string    body    套餐ID，为扩展接口，预留此参数。用户不需要配置。
  --previous_values.{*}
    optional    string    body    扩展接口，预留此参数。用户不需要配置。
  --service_id
    optional    string    body    服务ID，为扩展接口，预留此参数。用户不需要配置。
```

## 请求示例

1. 执行 `hcloud MRS UpdateClusterScaling/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MRS UpdateClusterScaling/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "parameters": {
      "instances": 1,
      "node_group": "value",
      "node_id": "value",
      "order_id": "value",
      "scale_type": "value",
      "scale_without_start": true,
      "server_ids": [
        {}
      ],
      "skip_bootstrap_scripts": "value",
      "task_node_info": {
        "data_volume_count": 1,
        "data_volume_size": 1,
        "data_volume_type": "value",
        "node_size": "value"
      }
    },
    "plan_id": "value",
    "previous_values": {
      "{*}": "value"
    },
    "service_id": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud MRS UpdateClusterScaling/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    string    操作结果。 - succeeded：操作成功 - 操作失败时返回的错误码信息如[错误码](https://support.huaweicloud.com/api-mrs/ErrorCode.html)所示。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": "succeeded"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
