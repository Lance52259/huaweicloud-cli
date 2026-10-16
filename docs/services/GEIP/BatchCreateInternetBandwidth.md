# BatchCreateInternetBandwidth

批量创建全域公网带宽

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/geip/internet-bandwidths/batch-create`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Apig-AppCode
    required    string    header    the jwt token. get it from API-GW service
  --domain_id
    required    string    path    -
  --internet_bandwidth.access_site
    required    string    body    接入点信息
  --internet_bandwidth.isp
    required    string    body    全域弹性公网IP所属线路
  --internet_bandwidth.size
    required    integer    body    全域公网带宽大小（出云方向）
  --internet_bandwidth.charge_mode
    optional    string    body    计费模式
  --internet_bandwidth.count
    optional    integer    body    批创个数
  --internet_bandwidth.description
    optional    string    body    - 功能说明：用户自定义的资源描述
    - 约束：
      - 值的长度最大512字符，由数字、字母、中文、_(下划线)、-（中划线）、.（点）组成。
  --internet_bandwidth.enterprise_project_id
    optional    string    body    - 企业项目ID。最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。
    - 创建全域弹性公网IP时，给全域弹性公网IP绑定企业项目ID。
    - 不指定该参数时，默认值是 0
    - 关于企业项目ID的获取及企业项目特性的详细信息，请参见[《企业管理用户指南》](https://support.huaweicloud.com/usermanual-em/zh-cn_topic_0126101490.html)。
  --internet_bandwidth.ingress_size
    optional    integer    body    全域公网带宽大小（入云方向）
  --internet_bandwidth.name
    optional    string    body    - 功能说明：全域公网带宽名称
    - 取值范围：1-64，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  --internet_bandwidth.tags.[N].key
    optional    string    body    - 功能说明：标签名称
    - 约束：
      - 创建的预定义标签如果与已有的预定义标签完全相同，则会覆盖已有的预定义标签；若只有“键”相同，“值”不同，则为新创建的预定义标签。
      - 键的长度最大36字符，由英文字母、数字、下划线、中划线、中文字符组成。
      - 单个资源最多可以添加20个标签。
  --internet_bandwidth.tags.[N].value
    optional    string    body    - 功能说明：标签值
    - 约束：
      - 值的长度最大43字符，由英文字母、数字、下划线、点、中划线、中文字符组成。
  --internet_bandwidth.type
    optional    string    body    全域公网带宽类型
```

## 请求示例

1. 执行 `hcloud GEIP BatchCreateInternetBandwidth --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP BatchCreateInternetBandwidth --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "internet_bandwidth": {
      "access_site": "value",
      "charge_mode": "value",
      "count": 1,
      "description": "value",
      "enterprise_project_id": "value",
      "ingress_size": 1,
      "isp": "value",
      "name": "value",
      "size": 1,
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ],
      "type": "value"
    }
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud GEIP BatchCreateInternetBandwidth --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "internet_bandwidths": [
    {
      "access_site": "cn-south-odin",
      "charge_mode": "bandwidth",
      "description": null,
      "domain_id": "f35feb8670a94a04a08d6628e0d5165b",
      "enterprise_project_id": 0,
      "id": "64bef4f0-1ff6-4601-9416-1ebec6560ccc",
      "ingress_size": 80,
      "isp": "BGP",
      "name": "test-0002",
      "ret_status": "successful",
      "size": 80,
      "status": "normal",
      "tags": [],
      "type": "standard"
    },
    {
      "access_site": "cn-south-odin",
      "charge_mode": "bandwidth",
      "description": null,
      "domain_id": "f35feb8670a94a04a08d6628e0d5165b",
      "enterprise_project_id": 0,
      "id": "8efa2f2e-dc96-4bae-9323-ab5c472ad4bf",
      "ingress_size": 80,
      "isp": "BGP",
      "name": "test-0001",
      "ret_status": "successful",
      "size": 80,
      "status": "normal",
      "tags": [],
      "type": "standard"
    }
  ],
  "request_id": "8bcadb5d-1bf4-42e8-909f-1606ecf781ce"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
