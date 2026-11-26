# ListAvailableFlavorsDetail

查询实例可变更的规格信息。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3.1/{{project_id}}/instances/{{instance_id}}/available-flavors`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
    - zh-cn
    - en-us
    
    **默认取值**:
    en-us
  --instance_id
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
```

## 请求示例

```bash
hcloud GaussDBforopenGauss ListAvailableFlavorsDetail --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  flavor_category.compute_flavor_groups.[N].group_type
    string    **参数解释**:
    性能规格。
    **取值范围**:
    - normal：独享型（1:8）。
    - normal2：独享型（1:4）。
    - armFlavors：鲲鹏独享型（1:8）。
    - exclusive：独享型（1:4），仅基础版集中式实例支持。
    - armExclusive：鲲鹏独享型（1:4），仅基础版集中式实例支持。
    - economical：惠选型（1:4）。
    - economical2：惠选型（1:8）。
    - armFlavors2：鲲鹏独享型（1:4）。
    - general：通用型（1:4）。
  flavor_category.compute_flavor_groups.[N].compute_flavors.[N].id
    string    **参数解释**:
    规格ID。
    **取值范围**:
    不涉及。
  flavor_category.compute_flavor_groups.[N].compute_flavors.[N].spec_code
    string    **参数解释**:
    规格编码。
    **取值范围**:
    不涉及。
  flavor_category.compute_flavor_groups.[N].compute_flavors.[N].iaas_code
    string    **参数解释**:
    IaaS规格编码。
    **取值范围**:
    不涉及。
  flavor_category.compute_flavor_groups.[N].compute_flavors.[N].vcpus
    string    **参数解释**:
    CPU核数。
    **取值范围**:
    不涉及。
  flavor_category.compute_flavor_groups.[N].compute_flavors.[N].ram
    string    **参数解释**:
    内存大小，单位GB。
    **取值范围**:
    不涉及。
  flavor_category.compute_flavor_groups.[N].compute_flavors.[N].supported_ipv6
    boolean    **参数解释**:
    是否支持IPv6。
    **取值范围**:
    - true：支持
    - false：不支持
  flavor_category.compute_flavor_groups.[N].compute_flavors.[N].az_status.{*}
    string    **参数解释**:
    规格在各个可用区的状态。
    **取值范围**:
    - normal：正常。
    - sellout：已售罄。
    - unknown：状态未知。
    - unsupported：不支持。
    - abandon：已废弃。
  flavor_category.volume_flavors.[N].io_type
    string    **参数解释**:
    IO类型。
    **取值范围**:
    - ULTRAHIGH：超高IO。
    - ESSD：极速型SSD。
  flavor_category.volume_flavors.[N].media_type
    string    **参数解释**:
    存储介质类型。
    **取值范围**:
    - SAS：高IO云硬盘。
    - SSD：超高IO云硬盘。
    - ESSD：极速型SSD云硬盘。
  flavor_category.volume_flavors.[N].az_status.{*}
    string    **参数解释**:
    存储规格在各个可用区的状态。
    **取值范围**:
    - normal：正常。
    - sellout：已售罄。
    - unknown：状态未知。
    - unsupported：不支持。
    - abandon：已废弃。
  flavor_category.volume_flavors.[N].support_compute_group_type.[N]
    array<string>    **参数解释**:
    该存储规格支持的计算规格组类型列表。
    **取值范围**:
    不涉及。
  flavor_category.dec_service_flavors.[N].type_code
    string    **参数解释**:
    类型编码。
    **取值范围**:
    不涉及。
  flavor_category.dec_service_flavors.[N].code
    string    **参数解释**:
    规格编码。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "flavor_category": {
    "compute_flavor_groups": [
      {
        "compute_flavors": [
          {
            "az_status": {
              "az1": "normal",
              "az2": "sellout"
            },
            "iaas_code": "iaas.c3.large.2",
            "id": "1f0b4e1d-6f8a-4b2e-9c3d-5e7f8a9b0c1d",
            "max_connections": "1000",
            "qps": "10000",
            "ram": "4",
            "spec_code": "c3.large.2",
            "supported_ipv6": true,
            "tps": "5000",
            "vcpus": "2"
          }
        ],
        "group_type": "normal"
      }
    ],
    "dec_service_flavors": [
      {
        "code": "dec.c3.large.2",
        "type_code": "dec.spec.cpu"
      }
    ],
    "volume_flavors": [
      {
        "az_status": {
          "az1": "normal"
        },
        "io_type": "ULTRAHIGH",
        "media_type": "SSD",
        "support_compute_group_type": [
          "normal",
          "normal2"
        ]
      }
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
