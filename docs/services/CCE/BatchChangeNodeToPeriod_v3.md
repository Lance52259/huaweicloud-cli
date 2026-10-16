# BatchChangeNodeToPeriod

该API用于将节点从按需计费模式转成包周期计费模式。
>集群管理的URL格式为：https://Endpoint/uri。其中uri为资源路径，也即API访问的路径。
>按需节点池中的节点转成包年/包月时，需要将集群升级到v1.19.16-r40、v1.21.11-r0、v1.23.9-r0、v1.25.4-r0以及其他更高版本的集群。
>当按需节点池中的节点转成包年/包月后，该节点不支持弹性缩容。
>按需计费节点绑定的资源（弹性公网IP）可能不支持同步变更计费模式，详情请参见[弹性云服务器ECS按需转包年/包月说明](https://support.huaweicloud.com/price-ecs/ecs_billing_5002.html)。


- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`POST /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/nodes/toperiod`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
  --nodeList.[N]
    required    array<string>    body    **参数解释**：
    要进行按需转包的CCE节点ID列表，示例如下：
    ```
    "nodeList": ["xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx", "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"]
    ```
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --periodOrderParam.periodNum
    required    integer    body    **参数解释**：
    包周期时间长度，不同局点、不同产品规格支持的范围可能不同，大部分局点支持：1-9月，1-3年，具体以接口返回为准。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --periodOrderParam.periodType
    required    string    body    **参数解释**：
    包周期单位
    **约束限制**：
    不涉及
    **取值范围**：
    - "month"：月
    - "year"：年
    **默认取值**：
    不涉及
  --apiVersion
    optional    string    body    **参数解释**：
    API版本
    **约束限制**：
    该值不可修改
    **取值范围**：
    不涉及
    **默认取值**：
    v3
  --includeResources.[N]
    optional    array<string>    body    **参数解释**：
    需要一起转包周期的资源类型列表，示例如下：
    ```
    "includeResources": ["eip"]
    ```
    **约束限制**：
    当前仅支持eip（弹性公网IP）资源
    **取值范围**：
    - "eip"：弹性公网IP
    **默认取值**：
    不涉及
  --kind
    optional    string    body    **参数解释**：
    API类型
    **约束限制**：
    该值不可修改
    **取值范围**：
    不涉及
    **默认取值**：
    Node
  --periodOrderParam.isAutoPay
    optional    boolean    body    **参数解释**：
    是否自动支付订单费用
    **约束限制**：
    不涉及
    **取值范围**：
    - true：自动支付
    - false：手动支付
    **默认取值**：
    false
  --periodOrderParam.isAutoRenew
    optional    boolean    body    **参数解释**：
    是否自动续费
    **约束限制**：
    不涉及
    **取值范围**：
    - true：自动续费
    - false：不自动续费
    **默认取值**：
    false
```

## 请求示例

1. 执行 `hcloud CCE BatchChangeNodeToPeriod/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCE BatchChangeNodeToPeriod/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "apiVersion": "value",
    "includeResources": [
      {}
    ],
    "kind": "value",
    "nodeList": [
      {}
    ],
    "periodOrderParam": {
      "isAutoPay": true,
      "isAutoRenew": true,
      "periodNum": 1,
      "periodType": "value"
    }
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CCE BatchChangeNodeToPeriod/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  orderId
    string    **参数解释**：
    提交订单成功后返回的订单ID
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "orderId": "CS260XXXXX1B3NPG"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
