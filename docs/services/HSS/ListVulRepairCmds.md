# ListVulRepairCmds

查询漏洞修复命令列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/vulnerability/repair-cmds`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --category
    optional    string    query    **参数解释**:
    类别
    **约束限制**:
    不涉及
    **取值范围**:
    - host：主机
    - container：容器
    - serverless：serverless场景
    
    **默认取值**:
    host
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
  --host_name
    optional    string    query    **参数解释**:
    主机名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
  --limit
    optional    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    不涉及
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --offset
    optional    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    默认为0
  --vul_name
    optional    string    query    **参数解释**:
    漏洞名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
  --cluster_id
    optional    string    body    **参数解释**:
    集群id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256
    **默认取值**:
    不涉及
  --data_list.[N].host_id_list.[N]
    optional    array<string>    body    **参数解释**:
    主机id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64
    **默认取值**:
    不涉及
  --data_list.[N].vul_id
    optional    string    body    **参数解释**:
    漏洞ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64
    **默认取值**:
    不涉及
  --host_data_list.[N].host_id
    optional    string    body    **参数解释**:
    主机id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64
    **默认取值**:
    不涉及
  --host_data_list.[N].vul_id_list.[N]
    optional    array<string>    body    **参数解释**:
    漏洞id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64
    **默认取值**:
    不涉及
  --is_container
    optional    boolean    body    **参数解释**:
    是否是容器场景
    **约束限制**:
    不涉及
    **取值范围**:
    - true：是容器场景
    - false：不是容器场景
    
    **默认取值**:
    false
  --select_type
    optional    string    body    **参数解释**:
    选择全部漏洞类型,该参数优先级高于data_list和host_data_list
    **约束限制**:
    不涉及
    **取值范围**:
    - all_vul：选择全部漏洞
    - all_host：选择全部主机漏洞
    - all_vul_container_host：选择所有容器节点
    - all_vul_container：选择所有容器
    
    **默认取值**:
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ListVulRepairCmds --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListVulRepairCmds --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cluster_id": "ebxxxx33-1xx5-1xx0-axx6-0255xxxxxx09",
    "data_list": [
      {
        "host_id_list": [
          {}
        ],
        "vul_id": "SUSE-SU-2022:2689-1"
      }
    ],
    "host_data_list": [
      {
        "host_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
        "vul_id_list": [
          {}
        ]
      }
    ],
    "is_container": false,
    "select_type": "all_vul"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "enterprise_project_id": "value",
    "host_name": "value",
    "limit": 1,
    "offset": 1,
    "vul_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS ListVulRepairCmds --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    总数
    **取值范围**:
    最小值0，最大值10000
  data_list.[N].host_id
    string    **参数解释**:
    主机ID
    **取值范围**:
    字符长度1-128
  data_list.[N].host_name
    string    **参数解释**:
    主机名称
    **取值范围**:
    字符长度1-256位
  data_list.[N].public_ip
    string    **参数解释**:
    服务器公网IP
    **取值范围**:
    字符长度0-128
  data_list.[N].private_ip
    string    **参数解释**:
    服务器私网IP
    **取值范围**:
    字符长度0-128
  data_list.[N].asset_value
    string    **参数解释**:
    主机的资产重要性
    **取值范围**:
    - important：重要资产
    - common：一般资产
    - test：测试资产
  data_list.[N].vul_name
    string    **参数解释**：
    漏洞名称
    **取值范围**：
    字符长度0-256位
  data_list.[N].vul_id
    string    **参数解释**:
    漏洞ID
    **取值范围**:
    字符长度0-64位
  data_list.[N].repair_cmd
    string    **参数解释**:
    修复命令行
    **取值范围**:
    字符范围1-256位
  data_list.[N].image_name
    string    **参数解释**:
    关联镜像名称
    **取值范围**:
    字符范围1-256位
  data_list.[N].image_id
    string    **参数解释**:
    关联镜像ID
    **取值范围**:
    字符范围1-256位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "asset_value": "common",
      "host_id": "bcxxxxad-6xxb-4xx4-8xxc-9127xxxxxxd7",
      "host_name": "ecs-test-01",
      "image_id": "image_id",
      "image_name": "image_name",
      "private_ip": "192.168.0.1",
      "public_ip": "100.1.1.0",
      "repair_cmd": "yum update freetype",
      "vul_id": "UTSA-2023-001306",
      "vul_name": "【安全公告：UTSA-2023-001306】-【CVE-2023-2004】"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
