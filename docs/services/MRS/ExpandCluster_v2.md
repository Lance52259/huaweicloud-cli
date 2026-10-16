# ExpandCluster

对MRS集群进行扩容。

- 云服务：MRS（MRS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/clusters/{{cluster_id}}/expand`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID
  --count
    required    integer    body    扩容节点数量
  --node_group_name
    required    string    body    节点组名称
  --az_code
    optional    string    body    支持跨AZ场景下的扩缩容，可以传入多个AZ，逗号分隔，如果为空或“”表示非跨az场景，不进行跨AZ扩缩容校验。
  --scale_without_start
    optional    boolean    body    扩容后是否选择不启动扩容节点上的组件。未填写时，默认启动组件。
    
    - true：扩容后不启动组件。
    - false：扩容后启动组件。
  --skip_bootstrap_scripts
    optional    boolean    body    扩容时是否在新增节点上跳过执行创建集群时指定的引导操作。未填写时，默认不执行引导操作。
```

## 请求示例

1. 执行 `hcloud MRS ExpandCluster/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MRS ExpandCluster/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "az_code": "value",
    "count": 1,
    "node_group_name": "value",
    "scale_without_start": true,
    "skip_bootstrap_scripts": true
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud MRS ExpandCluster/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    string    请求操作结果，succeeded为操作成功，failed为操作失败。非包周期节点组扩容请求下发成功时，会包含该字段且内容为success。
  order_id
    string    订单ID。对包周期节点组进行扩容时，会返回本次扩容产生的订单ID，需要客户到订单支付页面进行自主支付才能真正触发扩容。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "order_id": "CS2308231XXXXXXXX",
  "result": "successed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
