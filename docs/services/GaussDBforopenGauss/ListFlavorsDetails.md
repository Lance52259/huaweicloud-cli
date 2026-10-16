# ListFlavorsDetails

查询数据库的规格信息。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3.2/{{project_id}}/flavors`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --ha_mode
    optional    string    query    实例类型
    
    集中式centralization_standard
    
    分布式enterprise
  --limit
    optional    integer    query    查询记录数。默认为100，不能为负数，最小值为1，最大值为100。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
  --spec_code
    optional    string    query    规格编码
  --version
    optional    string    query    数据库版本号。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ListFlavorsDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ListFlavorsDetails --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "ha_mode": "value",
    "limit": 1,
    "offset": 1,
    "spec_code": "value",
    "version": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ListFlavorsDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  flavors.[N].vcpus
    string    CPU个数。
  flavors.[N].ram
    string    内存大小，单位为GB。
  flavors.[N].spec_code
    string    资源规格编码。例如：gaussdb.opengauss.ee.dn.m6.4xlarge.8.in。
  flavors.[N].az_status.{*}
    string    其中key是可用区编号，value是规格所在az的状态，包含以下状态：
    - normal，在售。
    - unsupported，暂不支持该规格。
    - sellout，售罄。
  flavors.[N].availability_zone.[N]
    array<string>    可用az
  flavors.[N].version
    string    数组形式版本号
  flavors.[N].name
    string    数组库引擎版本
  flavors.[N].group_type
    string    性能规格，包含以下状态：
    - normal：通用增强型。
    - normal2：通用增强Ⅱ型。
    - armFlavors：鲲鹏通用增强型。
    - dedicicatenormal ：x86独享型。
    - armlocalssd：鲲鹏通用型。
    - normallocalssd：x86通用型。
    - general：通用型。
    - dedicated：独享型，仅云盘SSD支持。
    - rapid：独享型，仅极速型SSD支持。
  total
    integer    查询总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "flavors": [
    {
      "availability_zone": [
        "az1",
        "az2"
      ],
      "az_status": {
        "az1": "normal",
        "az2": "normal"
      },
      "group_type": "normal",
      "name": "GaussDB",
      "ram": 2,
      "spec_code": "gaussdb.opengauss.ee.dn.m6.4xlarge.8.in",
      "vcpus": "1",
      "version": "V2.0-1.0"
    }
  ],
  "total": 10
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
