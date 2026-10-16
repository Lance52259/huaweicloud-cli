# ListCommonTips

获取部分提示信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/common/tips`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    每页显示个数，默认200
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
  --type
    optional    string    query    提示信息的类型，包含如下：
    - host_name：主机名称。
    - host_id：主机id。
    - public_ip：公网ip。
    - private_ip：私网ip。
    - vpc_id：vpc id。
    - cluster_id：集群id。
    - host_tags：主机标签。
```

## 请求示例

```bash
hcloud HSS ListCommonTips --cli-profile=profileName --project_id=value --limit=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  host_name.data_list.[N]
    array<string>    提示信息列表
  host_name.total_num
    integer    提示信息总数
  host_id.data_list.[N]
    array<string>    提示信息列表
  host_id.total_num
    integer    提示信息总数
  public_ip.data_list.[N]
    array<string>    提示信息列表
  public_ip.total_num
    integer    提示信息总数
  private_ip.data_list.[N]
    array<string>    提示信息列表
  private_ip.total_num
    integer    提示信息总数
  vpc_id.data_list.[N]
    array<string>    提示信息列表
  vpc_id.total_num
    integer    提示信息总数
  cluster_id.data_list.[N]
    array<string>    提示信息列表
  cluster_id.total_num
    integer    提示信息总数
  host_tags.data_list.[N].key
    string    资源标签key值
  host_tags.data_list.[N].values.[N]
    array<string>    资源标签values
  host_tags.total_num
    integer    资源标签总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cluster_id": {
    "data_list": [
      "cb5a8193-be3a-11f0-8f82-0255ac100b06"
    ],
    "total_num": 6
  },
  "host_id": {
    "data_list": [],
    "total_num": null
  },
  "host_name": {
    "data_list": [],
    "total_num": null
  },
  "host_tags": {
    "data_list": [
      {
        "key": "\u0026",
        "values": [
          "1"
        ]
      }
    ],
    "total_num": 1
  },
  "private_ip": {
    "data_list": [],
    "total_num": null
  },
  "public_ip": {
    "data_list": [],
    "total_num": null
  },
  "vpc_id": {
    "data_list": [],
    "total_num": null
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
