# RemovePublicipsFromSharedBandwidth

共享带宽移除弹性公网IP。

- 云服务：EIP（EIP）
- 接口版本：v2
- 请求方式：`POST /v2.0/{{project_id}}/bandwidths/{{bandwidth_id}}/remove`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --bandwidth_id
    required    string    path    带宽唯一标识
  --bandwidth.charge_mode
    required    string    body    弹性公网IP从共享带宽移除后，会为此弹性公网IP创建独占带宽进行计费。
     此参数表示弹性公网IP从共享带宽移除后，使用的独占带宽的计费类型。（bandwidth/traffic）
  --bandwidth.publicip_info.[N].publicip_id
    required    string    body    功能说明：带宽对应的弹性公网IP或IPv6端口PORT的唯一标识
  --bandwidth.size
    required    integer    body    弹性公网IP从共享带宽移除后，会为此弹性公网IP创建独占带宽进行计费。
     此参数表示弹性公网IP从共享带宽移除后，使用的独占带宽的带宽大小。（M）取值范围：默认为1~2000Mbit/s. 可能因为局点配置不同而不同。也跟带宽的计费模式（bandwidth/traffic）相关。
  --bandwidth.publicip_info.[N].publicip_type
    optional    string    body    功能说明：若publicip_id为弹性公网IP的id，则该字段可自动忽略。若publicip_id为IPv6端口PORT的id，则该字段必填：5_dualStack(目前仅北京4局点支持)
```

## 请求示例

1. 执行 `hcloud EIP RemovePublicipsFromSharedBandwidth/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EIP RemovePublicipsFromSharedBandwidth/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bandwidth": {
      "charge_mode": "value",
      "publicip_info": [
        {
          "publicip_id": "value",
          "publicip_type": "value"
        }
      ],
      "size": 1
    }
  },
  "path": {
    "bandwidth_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud EIP RemovePublicipsFromSharedBandwidth/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
