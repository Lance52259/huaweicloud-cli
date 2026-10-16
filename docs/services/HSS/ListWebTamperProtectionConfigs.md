# ListWebTamperProtectionConfigs

查询网页防篡改防护配置列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/webtamper/protection-configs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --type
    required    string    query    **参数解释**:
    网页防篡改类型
    **约束限制**:
    不涉及。
    **取值范围**:
    - container_wtp：容器网页防篡改
    
    **默认取值**:
    不涉及
  --cluster_id
    optional    string    query    **参数解释**：
    集群id
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度0-128位
    **默认取值**：
    不涉及
  --cluster_name
    optional    string    query    **参数解释**:
    集群名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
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
  --host_id
    optional    string    query    **参数解释**:
    服务器ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  --host_name
    optional    string    query    **参数解释**:
    服务器名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  --host_private_ip
    optional    string    query    **参数解释**:
    主机私有IP
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  --id
    optional    string    query    **参数解释**:
    网页防篡改配置ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --image_name
    optional    string    query    **参数解释**:
    镜像名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-512位
    **默认取值**:
    不涉及
  --image_version
    optional    string    query    **参数解释**:
    镜像版本
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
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
  --protect_type
    optional    string    query    **参数解释**:
    防护类型
    **约束限制**:
    不涉及。
    **取值范围**:
    - cluster：集群范围内防护
    - host：主机范围内防护
    
    **默认取值**:
    不涉及
  --status
    optional    string    query    **参数解释**:
    防护状态
    **约束限制**:
    不涉及。
    **取值范围**:
    - not_protect：未防护
    - protected：防护中
    - partial_protected：部分防护
    - protect_failed：防护失败
    - redundant：防护冗余
    
    **默认取值**:
    不涉及
  --web_app_name
    optional    string    query    **参数解释**:
    网站应用的名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListWebTamperProtectionConfigs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListWebTamperProtectionConfigs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_id": "value",
    "cluster_name": "value",
    "enterprise_project_id": "value",
    "host_id": "value",
    "host_name": "value",
    "host_private_ip": "value",
    "id": "value",
    "image_name": "value",
    "image_version": "value",
    "limit": 1,
    "offset": 1,
    "protect_type": "value",
    "status": "value",
    "type": "value",
    "web_app_name": "value"
  }
}
```

```bash
hcloud HSS ListWebTamperProtectionConfigs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    网页防篡改配置总数
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].id
    string    **参数解释**:
    网页防篡改配置id
    **取值范围**:
    字符长度1-64位
  data_list.[N].protect_mode
    string    **参数解释**:
    防护模式
    **取值范围**:
    - alarm：告警模式
    - block：拦截模式
  data_list.[N].monitor_process
    boolean    **参数解释**:
    是否对篡改行为进行进程监控
    **取值范围**:
    - true：监控篡改进程
    - false：不监控篡改进程
  data_list.[N].privileged_process_list.[N]
    array<string>    **参数解释**:
    特权进程路径
    **取值范围**:
    字符长度1-256位
  data_list.[N].privileged_child
    boolean    **参数解释**:
    特权进程的子进程是否仍享有特权
    **取值范围**:
    - true：特权进程的子进程依然是特权进程
    - false：特权进程的子进程不再是特权进程
  data_list.[N].protect_directory_info_list.[N].protect_directory
    string    **参数解释**：
    防护目录
    **取值范围**：
    字符长度1-256位
  data_list.[N].protect_directory_info_list.[N].exclude_child_directory_list.[N]
    array<string>    **参数解释**：
    需要排除的子目录
    **取值范围**：
    字符长度1-256位
  data_list.[N].protect_directory_info_list.[N].exclude_file_list.[N]
    array<string>    **参数解释**：
    需要排除的子文件
    **取值范围**：
    字符长度1-256位
  data_list.[N].protect_directory_info_list.[N].backup_directory
    string    **参数解释**：
    备份目录
    **取值范围**：
    字符长度1-256位
  data_list.[N].exclude_file_types.[N]
    array<string>    **参数解释**：
    防护排除的文件类型
    **取值范围**：
    字符长度1-32位
  data_list.[N].status
    string    **参数解释**:
    防护状态
    **取值范围**:
    - not_protect：未防护
    - protected：防护中
    - partial_protected：部分防护
    - protect_failed：防护失败
    - redundant：防护冗余
  data_list.[N].protected_container_nums
    integer    **参数解释**:
    防护中的容器数量
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].protected_event_nums
    integer    **参数解释**:
    当前防护配置产生的防护事件数量
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].resource_id
    string    **参数解释**:
    防护配置绑定的配额id
    **取值范围**:
    字符长度1-64位
  data_list.[N].container_wtp_info.web_app_name
    string    **参数解释**：
    网站应用名称
    **取值范围**：
    字符长度1-128位
  data_list.[N].container_wtp_info.image_name
    string    **参数解释**：
    镜像名称
    **取值范围**：
    字符长度1-512位
  data_list.[N].container_wtp_info.image_version
    string    **参数解释**：
    镜像版本
    **取值范围**：
    字符长度1-64位
  data_list.[N].container_wtp_info.image_type
    string    **参数解释**：
    镜像类型
    **取值范围**：
    - registry 仓库镜像
    - local 本地镜像
    - custom 自定义镜像
  data_list.[N].container_wtp_info.protect_type
    string    **参数解释**:
    防护类型
    **取值范围**:
    - cluster：对集群下的容器进行网页防篡改防护
    - host：对主机下的容器进行网页防篡改防护
  data_list.[N].container_wtp_info.cluster_info.cluster_id
    string    **参数解释**：
    集群ID
    **取值范围**：
    字符长度0-128位
  data_list.[N].container_wtp_info.cluster_info.cluster_name
    string    **参数解释**：
    集群名称
    **取值范围**：
    字符长度0-256位
  data_list.[N].container_wtp_info.cluster_info.cluster_version
    string    **参数解释**：
    集群版本
    **取值范围**：
    字符长度0-256位
  data_list.[N].container_wtp_info.cluster_info.cluster_type
    string    **参数解释**：
    集群类型
    **取值范围**：
    - cce：cce集群
    - ali：阿里云集群
    - tencent：腾讯云集群
    - azure：微软云集群
    - aws：亚马逊集群
    - self_built_hw：华为云自建集群
    - self_built_idc：IDC自建集群
  data_list.[N].container_wtp_info.cluster_label_list.[N].key
    string    **参数解释**:
    集群资源标签的键名
    **取值范围**:
    字符长度1-64位
  data_list.[N].container_wtp_info.cluster_label_list.[N].value
    string    **参数解释**:
    集群资源标签的值
    **取值范围**:
    字符长度0-128位
  data_list.[N].container_wtp_info.host_info.host_id
    string    **参数解释**:
    主机id
    **取值范围**:
    字符长度1-128位
  data_list.[N].container_wtp_info.host_info.host_name
    string    **参数解释**:
    主机名称
    **取值范围**:
    字符长度1-256位
  data_list.[N].container_wtp_info.host_info.host_private_ip
    string    **参数解释**:
    主机私网ip
    **取值范围**:
    字符长度1-128位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "container_wtp_info": {
        "cluster_info": {
          "cluster_id": "44axxxxx-0xxf-2xx1-9067-5exxxxx13436",
          "cluster_name": "my-cluster",
          "cluster_type": "cce",
          "cluster_version": "1.18.3"
        },
        "cluster_label_list": [
          {
            "key": "app_name",
            "value": "test_app"
          }
        ],
        "host_info": {
          "host_id": "4fe31ffc-330d-11f1-a771-fa163e5eb651",
          "host_name": "主机名称",
          "host_private_ip": "127.0.0.1"
        },
        "image_name": "registry-cbu.huawei.com/scc_hss_container/hostguard",
        "image_type": "custom",
        "image_version": "3.2.22.x86_64",
        "protect_type": "cluster",
        "web_app_name": "test"
      },
      "exclude_file_types": [
        "log"
      ],
      "id": "60axxxxx-0xxf-4xx1-be38-5exxxxx1362f",
      "monitor_process": true,
      "privileged_child": false,
      "privileged_process_list": [
        "/usr/local/opa"
      ],
      "protect_directory_info_list": [
        {
          "backup_directory": "/var/temp/wtp_backup",
          "exclude_child_directory_list": [
            "/root/www/log"
          ],
          "exclude_file_list": [
            "/root/www/image/logo.png"
          ],
          "protect_directory": "/root/www"
        }
      ],
      "protect_mode": "alarm",
      "protected_container_nums": 14,
      "protected_event_nums": 5,
      "resource_id": "21axxxxx-0xxf-2xx1-be67-5exxxxx13783",
      "status": "not_protect"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
