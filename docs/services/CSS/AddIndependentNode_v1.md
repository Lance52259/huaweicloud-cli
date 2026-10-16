# AddIndependentNode

由于集群数据面业务的增长或者不确定性，很难在一开始就能够把集群的规模形态想明白，该接口能够在非独立master和client的集群上面独立master、client角色。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/type/{{type}}/independent`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定需要独立master或client的集群ID。
  --type
    required    string    path    指定待新增独立节点类型。
    - ess-master：Master节点。
    - ess-client：Client节点。
  --type.flavor_ref
    required    string    body    规格id，该参数通过[获取实例规格列表](ListFlavors.xml)接口获取，根据集群版本选择所需要的规格id
  --type.node_size
    required    integer    body    要独立节点个数。
    - 如果路径参数type取值为“ess-master”即新增独立master节点，节点个数必须为大于等于三且小于等于10的奇数。
    - 如果路径参数type取值为“ess-client”即新增独立client节点，节点个数要求大于等于1小于等于32。
  --is_auto_pay
    optional    integer    body    是否自动支付。下单订购后，是否自动从客户的华为云账户中支付，而不需要客户手动去进行支付。
  --type.volume_size
    optional    integer    body    **参数解释**：
    节点存储大小。
    **约束限制**：
    - flavor_ref参数是本地盘规格时，不能设置此参数。
    - 必须为大于0且为4和10的公倍数，单位：GB。
    **取值范围**：
    磁盘规格大小可以通过过[获取实例规格列表](ListFlavors.xml)中diskrange属性获得。
    **默认取值**：
    flavor_ref参数不是本地盘规格时：
    - 新增独立冷数据节点：默认100G与节点规格支持的最小磁盘容量取较大者。
    - 新增独立master或client节点：默认大小为40G，且不可更改。
    
    >新增独立冷数据节点，推荐大于100G。
  --type.volume_type
    optional    string    body    节点存储类型：取值为ULTRAHIGH，COMMON，HIGH。
```

## 请求示例

1. 执行 `hcloud CSS AddIndependentNode/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS AddIndependentNode/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "is_auto_pay": 1,
    "type": {
      "flavor_ref": "value",
      "node_size": 1,
      "volume_size": 1,
      "volume_type": "value"
    }
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value",
    "type": "value"
  }
}
```

```bash
hcloud CSS AddIndependentNode/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    集群ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "320afa24-ff2a-4f44-8460-6ba95e512ad4"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
