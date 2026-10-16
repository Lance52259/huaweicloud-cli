# ShowBandwidths

获取实例各个分片带宽。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/bandwidths`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
```

## 请求示例

```bash
hcloud DCS ShowBandwidths --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  bandwidth
    integer    实例当前带宽(Mbit/s)。
  max_bandwidth
    integer    实例最大带宽(Mbit/s)。
  allow_modify
    boolean    是否支持调带宽。
  group_bandwidths.[N].group_id
    string    分片ID。
  group_bandwidths.[N].updated_at
    string    更新时间，UTC时间。
  group_bandwidths.[N].bandwidth
    integer    当前带宽(Mbit/s)。
  group_bandwidths.[N].max_bandwidth
    integer    最大带宽(Mbit/s)。
  group_bandwidths.[N].assured_bandwidth
    integer    基准带宽(Mbit/s)。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "allow_modify": true,
  "bandwidth": 900,
  "group_bandwidths": [
    {
      "assured_bandwidth": 200,
      "bandwidth": 300,
      "group_id": "6e19e25d-44fb-4a0b-bd46-3046baa30027",
      "max_bandwidth": 2000,
      "updated_at": null
    },
    {
      "assured_bandwidth": 200,
      "bandwidth": 300,
      "group_id": "1a64e15b-b4a4-4de8-8f35-5fb4faae2460",
      "max_bandwidth": 2000,
      "updated_at": null
    },
    {
      "assured_bandwidth": 200,
      "bandwidth": 300,
      "group_id": "e407d2bf-893a-4e8e-8b83-3ab3c0f7d755",
      "max_bandwidth": 2000,
      "updated_at": null
    }
  ],
  "max_bandwidth": 6000
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
