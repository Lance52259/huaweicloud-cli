# ListImageRiskConfigs

查询镜像安全配置检测结果列表，当前支持检测CentOS 7、Debian 10、EulerOS和Ubuntu16镜像的系统配置项、SSH应用配置项。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/image/baseline/risk-configs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --image_type
    required    string    query    **参数解释**
    用于筛选指定类型的镜像安全配置检测结果，不同类型对应不同镜像存储位置
    **约束限制**
    取值必须在指定范围内，否则返回空结果
    **取值范围**
    - private_image： 私有镜像仓库
    - shared_image： 共享镜像仓库
    - local_image： 本地镜像
    - instance_image： 企业镜像
    - registry： 仓库镜像
    - local： 本地镜像，用于查询全局数据
    **默认取值**
    无
  --check_name
    optional    string    query    **参数解释**
    安全配置检测的基线名称，用于筛选指定基线的检测结果（如'CentOS 7'、'EulerOS'等）
    **约束限制**
    仅支持功能介绍中列出的系统基线（CentOS 7、Debian 10、EulerOS、Ubuntu16）
    **取值范围**
    支持的基线名称列表详见功能介绍
    **默认取值**
    无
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
  --image_id
    optional    string    query    **参数解释**
    镜像的唯一标识，用于精准筛选指定镜像的安全配置检测结果，优先级高于image_name+image_version
    **约束限制**
    传入后将忽略image_name和image_version参数，直接按ID筛选
    **取值范围**
    镜像id，字符长度0~128位
    **默认取值**
    无
  --image_name
    optional    string    query    **参数解释**
    镜像的名称，用于精准筛选指定名称的镜像安全配置检测结果
    **约束限制**
    支持模糊匹配（如传入'euler'可匹配所有名称含'euler'的镜像）
    **取值范围**
    符合镜像名称命名规范的字符串
    **默认取值**
    无
  --image_version
    optional    string    query    **参数解释**
    镜像的版本标识，用于筛选指定版本的镜像安全配置检测结果，与image_name配合使用
    **约束限制**
    仅当指定image_name时传参有效，否则筛选条件不生效
    **取值范围**
    符合镜像版本命名规范的字符串
    **默认取值**
    无
  --instance_id
    optional    string    query    **参数解释**
    华为云SWR（软件仓库）企业版实例的唯一标识，用于筛选指定企业仓库实例下的镜像检测结果
    **约束限制**
    仅当image_type为private_image且使用SWR企业版时有效，共享版/本地镜像传参无效
    **取值范围**
    SWR企业版实例ID
    **默认取值**
    无
  --limit
    optional    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    不涉及
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --namespace
    optional    string    query    **参数解释**
    镜像仓库的组织（命名空间）名称，用于筛选指定组织下的镜像检测结果，仅私有/共享镜像仓库有效
    **约束限制**
    仅当image_type为private_image或shared_image时有效，其他类型传参无效
    **取值范围**
    符合镜像仓库组织命名规范的字符串
    **默认取值**
    无
  --offset
    optional    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    默认为0
  --severity
    optional    string    query    **参数解释**
    镜像安全配置检测结果的风险等级，用于筛选指定风险等级的检测记录
    **约束限制**
    取值必须在指定范围内，否则返回空结果
    **取值范围**
    - Security：安全
    - Low：低危
    - Medium：中危
    - High：高危
    **默认取值**
    无
  --standard
    optional    string    query    **参数解释**
    安全配置检测遵循的标准，用于筛选符合指定标准的检测结果
    **约束限制**
    取值必须在指定范围内，否则返回空结果
    **取值范围**
    - cn_standard：等保合规标准
    - hw_standard：云安全实践标准
    **默认取值**
    无
```

## 请求示例

1. 执行 `hcloud HSS ListImageRiskConfigs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListImageRiskConfigs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "check_name": "value",
    "enterprise_project_id": "value",
    "image_id": "value",
    "image_name": "value",
    "image_type": "value",
    "image_version": "value",
    "instance_id": "value",
    "limit": 1,
    "namespace": "value",
    "offset": 1,
    "severity": "value",
    "standard": "value"
  }
}
```

```bash
hcloud HSS ListImageRiskConfigs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**
    符合筛选条件的镜像安全配置检测结果总记录数
    **取值范围**
    取值0-2147483647
  data_list.[N].severity
    string    **参数解释**
    镜像安全配置检测结果的风险等级，用于筛选指定风险等级的检测记录
    **取值范围**
    - Security：安全
    - Low：低危
    - Medium：中危
    - High：高危
  data_list.[N].check_name
    string    **参数解释**
    安全配置检测的基线名称，用于筛选指定基线的检测结果（如'CentOS 7'、'EulerOS'等）
    **取值范围**
    支持的基线名称列表详见功能介绍
  data_list.[N].check_type
    string    **参数解释**
    用于区分基线的类型
    **取值范围**
    字符长度0-256位
  data_list.[N].standard
    string    **参数解释**
    安全配置检测遵循的标准，用于筛选符合指定标准的检测结果
    **约束限制**
    取值必须在指定范围内，否则返回空结果
    **取值范围**
    - cn_standard：等保合规标准
    - hw_standard：云安全实践标准
  data_list.[N].check_rule_num
    integer    **参数解释**
    该基线对应的安全配置检测总检查项数量
    **取值范围**
    取值0-2097152
  data_list.[N].failed_rule_num
    integer    **参数解释**
    该基线检测中未通过（存在安全风险）的检查项数量
    **取值范围**
    取值0-2097152
  data_list.[N].check_type_desc
    string    **参数解释**
    该基线的详细描述，说明基线的检测目的、适用场景等信息
    **取值范围**
    字符长度0-65534位，支持中文、英文、数字、常用标点符号及空格
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "check_name": "CentOS 7",
      "check_rule_num": 3,
      "check_type": "CentOS 7",
      "check_type_desc": "本规范着重于从XXX",
      "failed_rule_num": 0,
      "severity": "Low",
      "standard": "cn_standard"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
