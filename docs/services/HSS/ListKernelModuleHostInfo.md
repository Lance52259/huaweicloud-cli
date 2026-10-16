# ListKernelModuleHostInfo

查询指定内核模块的服务器列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/asset/host/kernel-module`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    query    **参数解释**:
    内核模块名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256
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
  --host_ip
    optional    string    query    **参数解释**:
    服务器IP
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-64
    **默认取值**:
    不涉及
  --host_name
    optional    string    query    **参数解释**:
    服务器名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-64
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
  --part_match
    optional    boolean    query    **参数解释**:
    是否模糊匹配，默认false表示精确匹配
    **约束限制**:
    不涉及
    **取值范围**:
    - true：模糊匹配
    - false：精确匹配
    
    **默认取值**:
    false
```

## 请求示例

1. 执行 `hcloud HSS ListKernelModuleHostInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListKernelModuleHostInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "host_ip": "value",
    "host_name": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "part_match": true
  }
}
```

```bash
hcloud HSS ListKernelModuleHostInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**
    总数
    **取值范围**
    最小值0，最大值10000
  data_list.[N].agent_id
    string    **参数解释**
    agent id
    **取值范围**
    字符长度1-64
  data_list.[N].host_id
    string    **参数解释**
    主机id
    **取值范围**
    字符长度1-64
  data_list.[N].host_name
    string    **参数解释**
    服务器名称
    **取值范围**
    字符长度1-64
  data_list.[N].host_ip
    string    **参数解释**
    服务器ip
    **取值范围**
    字符长度1-64
  data_list.[N].kernel_module_info.name
    string    **参数解释**:
    内核模块名称
    **取值范围**:
    字符长度0-256
  data_list.[N].kernel_module_info.file_name
    string    **参数解释**:
    文件名称
    **取值范围**:
    字符长度0-256
  data_list.[N].kernel_module_info.version
    string    **参数解释**:
    内核模块版本号
    **取值范围**:
    字符长度0-64
  data_list.[N].kernel_module_info.srcversion
    string    **参数解释**:
    源码版本号
    **取值范围**:
    字符长度0-64
  data_list.[N].kernel_module_info.path
    string    **参数解释**:
    文件路径
    **取值范围**:
    字符长度0-1024
  data_list.[N].kernel_module_info.size
    integer    **参数解释**:
    文件大小
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].kernel_module_info.mode
    string    **参数解释**:
    文件权限
    **取值范围**:
    字符长度0-32
  data_list.[N].kernel_module_info.uid
    integer    **参数解释**:
    文件用户ID
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].kernel_module_info.ctime
    integer    **参数解释**:
    文件创建时间
    **取值范围**:
    最小值0，最大值2^63-1
  data_list.[N].kernel_module_info.mtime
    integer    **参数解释**:
    最后修改时间
    **取值范围**:
    最小值0，最大值2^63-1
  data_list.[N].kernel_module_info.hash
    string    **参数解释**:
    文件哈希
    **取值范围**:
    字符长度0-64
  data_list.[N].kernel_module_info.desc
    string    **参数解释**:
    内核模块描述信息
    **取值范围**:
    字符长度0-256
  data_list.[N].kernel_module_info.record_time
    integer    **参数解释**:
    扫描时间
    **取值范围**:
    最小值0，最大值2^63-1
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "agent_id": "0468ae863af2d520b4e426c725b1c2f32ec7aefda934135e66a8e1e4a6fec6d9",
      "host_id": "44b23fe0-ac3d-4afc-a730-b4cece1602bd",
      "host_ip": "192.168.0.120",
      "host_name": "ecs-5203460302",
      "kernel_module_info": {
        "ctime": 1686050078,
        "desc": "Virtio network driver",
        "file_name": "virtio_net.ko.xz",
        "hash": "f14edaaae23e7741d923199326d67b99d536a2679f6221685697d4f8f0e2944d",
        "mode": "-rw-r--r--",
        "mtime": 1679856808,
        "name": "virtio_net",
        "path": "/lib/modules/5.10.0-60.18.0.50.r865_35.hce2.x86_64/kernel/drivers/net/virtio_net.ko.xz",
        "record_time": 1743408098179,
        "size": 35740,
        "srcversion": "59C4CA8527D365091B08EE1",
        "uid": 0,
        "version": ""
      }
    }
  ],
  "total_num": 38
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
