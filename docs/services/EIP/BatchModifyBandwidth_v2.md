# BatchModifyBandwidth

批量更新带宽，共享带宽和包周期带宽该接口不适用。

- 云服务：EIP（EIP）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/batch-bandwidths/modify`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --bandwidths.[N].id
    required    string    body    - 功能说明：带宽唯一标识
  --bandwidths.[N].charge_mode
    optional    string    body    功能说明：按流量计费,按带宽计费还是按增强型95计费。
     取值范围：bandwidth，traffic，95peak_plus(按增强型95计费)不返回或者为空时表示是bandwidth。
     约束：只有共享带宽支持95peak_plus（按增强型95计费），按增强型95计费时需要指定保底百分比，默认是20%。
  --bandwidths.[N].name
    optional    string    body    取值范围：1-64，支持数字、字母、中文、_(下划线)、-（中划线），为空表示不修改名称
     功能说明：带宽名称
     约束：name、size必须有一个参数有值
  --bandwidths.[N].size
    optional    integer    body    取值范围：默认1Mbit/s~2000Mbit/s（具体范围以各区域配置为准，请参见控制台对应页面显示），不带此参数时表示不修改大小
     功能说明：带宽大小，单位Mbit/s。
     约束：name、size必须有一个参数有值
     如果传入的参数为小数（如 10.2）或者字符类型（如“10”），会自动强制转换为整数。
     约束：name、size必须要有一个参数有值。
     调整带宽时的最小单位会根据带宽范围不同存在差异:
     小于等于300Mbit/s：默认最小单位为1Mbit/s。
     300Mbit/s~1000Mbit/s：默认最小单位为50Mbit/s。
     大于1000Mbit/s：默认最小单位为500Mbit/s。
```

## 请求示例

1. 执行 `hcloud EIP BatchModifyBandwidth/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EIP BatchModifyBandwidth/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bandwidths": [
      {
        "charge_mode": "value",
        "id": "value",
        "name": "value",
        "size": 1
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud EIP BatchModifyBandwidth/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success_resources.[N].id
    string    - 功能说明：更新成功的带宽id
  failure_resources.[N].id
    string    - 功能说明：更新失败的带宽id
  failure_resources.[N].code
    string    - 功能说明：错误码
  failure_resources.[N].message
    string    - 功能说明：错误信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "failure_resources": [
    {
      "code": "VPC.0319",
      "id": "f2549bed-c419-4f58-9609-7ade104772bb",
      "message": "updateBandwidth bandwidth failed. the bandwidth is share bandwidth."
    }
  ],
  "success_resources": [
    {
      "id": "837d84a0-b940-4401-9477-4a99de1979a7"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
