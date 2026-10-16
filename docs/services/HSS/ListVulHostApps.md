# ListVulHostApps

查询受影响服务器详情-软件列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/vulnerability/{{host_id}}/apps`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --host_id
    required    string    path    **参数解释**:
    主机id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128
    **默认取值**:
    不涉及
  --container_id
    optional    string    query    **参数解释**:
    存在漏洞的容器ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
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
  --handle_status
    optional    string    query    **参数解释**:
    漏洞处置状态
    **约束限制**:
    不涉及
    **取值范围**:
    - handled : 已处理
    - unhandled : 未处理
    
    **默认取值**:
    不涉及
  --is_container
    optional    boolean    query    **参数解释**:
    是否是容器场景
    **约束限制**:
    不涉及
    **取值范围**:
    - true：是容器场景
    - false：不是容器场景
    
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
  --vul_id
    optional    string    query    **参数解释**:
    漏洞ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListVulHostApps --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListVulHostApps --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "host_id": "value",
    "project_id": "value"
  },
  "query": {
    "container_id": "value",
    "enterprise_project_id": "value",
    "handle_status": "value",
    "is_container": true,
    "limit": 1,
    "offset": 1,
    "vul_id": "value"
  }
}
```

```bash
hcloud HSS ListVulHostApps --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data_list.[N].app_name
    string    **参数解释**:
    app名称
    **取值范围**:
    字符长度1-128位
  data_list.[N].path
    string    **参数解释**:
    存在漏洞的软件路径，仅应用漏洞、应急漏洞等存在软件路径的漏洞类型查询时存在该字段（注：该字段即将弃用，请使用paths字段获取软件路径相关信息）
    **取值范围**:
    字符长度1-512位
  data_list.[N].paths.[N].app_path
    string    **参数解释**:
    存在漏洞的软件路径
    **取值范围**:
    字符长度1-512位
  data_list.[N].paths.[N].app_version
    string    **参数解释**:
    软件版本
    **取值范围**:
    字符长度1-64位
  data_list.[N].paths.[N].status
    string    **参数解释**:
    漏洞状态
    **取值范围**:
    - vul_status_unfix：未处理
    - vul_status_ignored：已忽略
    - vul_status_verified：验证中
    - vul_status_fixing：修复中
    - vul_status_fixed：修复成功
    - vul_status_reboot：修复成功待重启
    - vul_status_failed：修复失败
    - vul_status_fix_after_reboot：请重启主机再次修复
  data_list.[N].rule
    string    **参数解释**:
    软件命中的漏洞匹配规则
    **取值范围**:
    字符长度1-512位
  total_num
    integer    **参数解释**:
    总数
    **取值范围**:
    取值0-2147483647
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "app_name": "mysql",
      "path": "/usr/sbin",
      "paths": [
        {
          "app_path": "/usr/sbin",
          "app_version": "5.7.22",
          "status": "vul_status_unfix"
        }
      ],
      "rule": "Your mysql version has this vulnerability. Current version: 5.7.22 Versions with this vulnerability: (5.7.0,5.7.24)"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
