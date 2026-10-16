# ListVulContainerApps

查询单个漏洞影响的容器app信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/vulnerability/container/apps`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --container_id
    required    string    query    受影响容器id
  --handle_status
    required    string    query    漏洞的处理状态，包含如下：
      -unhandled : 未处理
      -handled : 已处理
  --vul_id
    required    string    query    漏洞ID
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
  --limit
    optional    integer    query    每页条数
  --offset
    optional    integer    query    偏移量：指定返回记录的开始位置，必须为数字，取值范围为大于或等于0，默认0
```

## 请求示例

1. 执行 `hcloud HSS ListVulContainerApps --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListVulContainerApps --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "container_id": "value",
    "enterprise_project_id": "value",
    "handle_status": "value",
    "limit": 1,
    "offset": 1,
    "vul_id": "value"
  }
}
```

```bash
hcloud HSS ListVulContainerApps --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    总数
  data_list.[N].app_name
    string    软件名称
  data_list.[N].paths.[N].status
    string    处理状态
  data_list.[N].paths.[N].app_version
    string    软件版本
  data_list.[N].paths.[N].app_path
    string    软件路径
  data_list.[N].rule
    string    规则
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "app_name": "nginx",
      "paths": [
        {
          "app_path": "/opt/nginx",
          "app_version": "1.0.1",
          "status": "vul_status_unfix"
        }
      ],
      "rule": "your nginx version has this vulnerability. Current version xxx."
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
