# ListBindedEips

查询实例已绑定EIP列表。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/public-ips`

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
  --limit
    optional    integer    query    查询记录数。默认为50，不能为负数，最小值为1，最大值为50。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ListBindedEips --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ListBindedEips --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud GaussDBforopenGauss ListBindedEips --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  public_ips.[N].public_ip_id
    string    弹性公网ID。
  public_ips.[N].public_ip_type
    string    弹性公网类型。
  public_ips.[N].port_id
    string    端口ID。
  public_ips.[N].public_ip_address
    string    弹性公网IP。
  public_ips.[N].private_ip_address
    string    内网地址。
  public_ips.[N].bandwidth_id
    string    带宽ID。
  public_ips.[N].bandwidth_name
    string    带宽名称。
  public_ips.[N].bandwidth_share_type
    string    带宽共享类型。
  public_ips.[N].bandwidth_size
    integer    带宽大小。
  public_ips.[N].applied_at
    string    修改时间，格式为“yyyy-mm-ddThh:mm:ssZ”。
    其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+08:00。
  total_count
    integer    总记录数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "public_ips": [
    {
      "applied_at": "2022-08-09T03:06:52+0800",
      "bandwidth_id": "7ae23d75-3150-4957-94ae-9352b15f140e",
      "bandwidth_name": "Bandwidth_2021-12-08-16-39-27",
      "bandwidth_share_type": "PER",
      "bandwidth_size": 5,
      "port_id": "a8d606bf-7e20-463d-afed-b7fc2909aa7d",
      "private_ip_address": "192.168.0.133",
      "public_ip_address": "100.95.156.144",
      "public_ip_id": "78458261-5175-4254-8242-5959115d379a",
      "public_ip_type": "5_g-vm"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
