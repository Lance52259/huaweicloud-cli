# RunInstanceAction

CN横向扩容/DN分片扩容/磁盘扩容

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/action`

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
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
  --enlarge_volume.size
    optional    integer    body    GaussDB磁盘大小要求（分片数*40GB）的倍数；取值范围：（分片数*40GB）~（分片数*16TB）
  --expand_cluster.coordinators.[N].az_code
    optional    string    body    新增CN横向扩容每个节点的可用区。如果需要扩容多个CN，请分别填写待扩容CN所在的可用区。
    
    不同区域的可用区请参考[地区和终端节点](https://developer.huaweicloud.com/endpoint)。
    
    说明：
    扩容后，实例中CN节点的数量必须小于或等于两倍的分片数量。
  --expand_cluster.shard.count
    optional    integer    body    新增的DN分片扩容数大小
  --is_auto_pay
    optional    string    body    包周期实例时可指定，表示是否自动从账户中支付，此字段不影响自动续订的支付方式。
    
    true，表示自动从账户中支付。
    false，表示手动从账户中支付，默认为该方式。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss RunInstanceAction --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss RunInstanceAction --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "enlarge_volume": {
      "size": 1
    },
    "expand_cluster": {
      "coordinators": [
        {
          "az_code": "value"
        }
      ],
      "shard": {
        "count": 1
      }
    },
    "is_auto_pay": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss RunInstanceAction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    **参数解释**:
    任务ID。按需实例时仅返回任务ID。
    **取值范围**:
    不涉及。
  order_id
    string    **参数解释**:
    订单ID。包周期实例时仅返回订单ID。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "2b414788a6004883a02390e2eb0ea227"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
