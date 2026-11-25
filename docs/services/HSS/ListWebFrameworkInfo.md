# ListWebFrameworkInfo

查询指定主机的Web框架信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/asset/{{host_id}}/web-framework`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --host_id
    required    string    path    **参数解释**:
    服务器ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  --category
    required    string    query    **参数解释**:
    资产类别
    **约束限制**:
    不涉及
    **取值范围**:
    - host：主机资产
    - container：容器资产
    - serverless：Serverless安全场景
    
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
  --file_name
    optional    string    query    **参数解释**:
    文件名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256
    **默认取值**:
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ListWebFrameworkInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListWebFrameworkInfo --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "host_id": "value",
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "enterprise_project_id": "value",
    "file_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS ListWebFrameworkInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    总数
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].catalogue
    string    **参数解释**:
    分类
    **取值范围**:
    字符长度1-32
  data_list.[N].name
    string    **参数解释**:
    web框架名称
    **取值范围**:
    字符长度1-256
  data_list.[N].file_name
    string    **参数解释**:
    web框架文件名称
    **取值范围**:
    字符长度1-256
  data_list.[N].file_type
    string    **参数解释**:
    web框架文件类型
    **取值范围**:
    字符长度1-32
  data_list.[N].version
    string    **参数解释**:
    web框架版本
    **取值范围**:
    字符长度1-512
  data_list.[N].path
    string    **参数解释**:
    web框架文件路径
    **取值范围**:
    字符长度1-512
  data_list.[N].hash
    string    **参数解释**:
    web框架文件哈希
    **取值范围**:
    字符长度1-64
  data_list.[N].mode
    string    **参数解释**:
    web框架文件权限
    **取值范围**:
    字符长度1-32
  data_list.[N].pid
    integer    **参数解释**:
    web框架进程pid
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].uid
    integer    **参数解释**:
    web框架进程uid
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].gid
    integer    **参数解释**:
    web框架进程gid
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].proc_path
    string    **参数解释**:
    web框架进程路径
    **取值范围**:
    字符长度1-1024
  data_list.[N].record_time
    integer    **参数解释**:
    web框架扫描时间
    **取值范围**:
    最小值0，最大值2^63-1
  data_list.[N].container_id
    string    **参数解释**:
    容器id
    **取值范围**:
    字符长度1-128
  data_list.[N].container_name
    string    **参数解释**:
    容器名称
    **取值范围**:
    字符长度1-256
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "catalogue": "web-framework",
      "container_id": "id",
      "container_name": "name",
      "file_name": "org.springframework_spring-web-5.3.27.jar",
      "file_type": "jar",
      "gid": 0,
      "hash": "61248609e0ef898cc2744bf8d1d80530ab58837b29e8eed233506a99b4f96329",
      "mode": "-rw-r--r--",
      "name": "spring-web",
      "path": "/opt/atlassian/confluence/confluence/WEB-INF/lib/org.springframework_spring-web-5.3.27.jar",
      "pid": 11425,
      "proc_path": "/opt/atlassian/confluence/jre/bin/java",
      "record_time": 1758258950919,
      "uid": 0,
      "version": "5.3.27"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
