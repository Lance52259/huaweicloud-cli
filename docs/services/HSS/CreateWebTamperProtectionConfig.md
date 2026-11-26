# CreateWebTamperProtectionConfig

创建网页防篡改防护配置。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/webtamper/protection-configs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
    required    string    body    **参数解释**:
    网页防篡改的类型
    **约束限制**:
    不涉及
    **取值范围**:
    - container_wtp：容器网页防篡改
    
    **默认取值**:
    不涉及
  --container_wtp_info.cluster_id
    optional    string    body    **参数解释**:
    集群id
    **约束限制**:
    protect_type值为“cluster”时有效
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  --container_wtp_info.cluster_label_list.[N].key
    optional    string    body    **参数解释**:
    集群资源标签的键名
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  --container_wtp_info.cluster_label_list.[N].value
    optional    string    body    **参数解释**:
    集群资源标签的值
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  --container_wtp_info.host_id
    optional    string    body    **参数解释**:
    主机id
    **约束限制**:
    protect_type值为“host”时有效
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  --container_wtp_info.protect_image_list.[N].exclude_file_types.[N]
    optional    array<string>    body    **参数解释**：
    防护排除的文件类型
    **约束限制**:
    不涉及
    **取值范围**：
    字符长度1-32位
    **默认取值**:
    不涉及
  --container_wtp_info.protect_image_list.[N].image_name
    optional    string    body    **参数解释**：
    镜像名称
    **约束限制**:
    不涉及
    **取值范围**：
    字符长度1-256位
    **默认取值**:
    不涉及
  --container_wtp_info.protect_image_list.[N].image_type
    optional    string    body    **参数解释**：
    镜像类型
    **约束限制**:
    不涉及
    **取值范围**：
    - registry 仓库镜像
    - local 本地镜像
    - custom 自定义镜像
    
    **默认取值**:
    custom
  --container_wtp_info.protect_image_list.[N].image_version
    optional    string    body    **参数解释**：
    镜像版本
    **约束限制**:
    不涉及
    **取值范围**：
    字符长度0-64位
    **默认取值**:
    不涉及
  --container_wtp_info.protect_image_list.[N].protect_directory_info_list.[N].backup_directory
    optional    string    body    **参数解释**：
    备份目录
    **约束限制**:
    不涉及
    **取值范围**：
    字符长度1-256位
    **默认取值**:
    不涉及
  --container_wtp_info.protect_image_list.[N].protect_directory_info_list.[N].exclude_child_directory_list.[N]
    optional    array<string>    body    **参数解释**：
    需要排除的子目录
    **约束限制**:
    不涉及
    **取值范围**：
    字符长度1-256位
    **默认取值**:
    不涉及
  --container_wtp_info.protect_image_list.[N].protect_directory_info_list.[N].exclude_file_list.[N]
    optional    array<string>    body    **参数解释**：
    需要排除的子文件
    **约束限制**:
    不涉及
    **取值范围**：
    字符长度1-256位
    **默认取值**:
    不涉及
  --container_wtp_info.protect_image_list.[N].protect_directory_info_list.[N].protect_directory
    optional    string    body    **参数解释**：
    防护目录
    **约束限制**:
    不涉及
    **取值范围**：
    字符长度1-256位
    **默认取值**:
    不涉及
  --container_wtp_info.protect_type
    optional    string    body    **参数解释**:
    防护类型
    **约束限制**:
    不涉及
    **取值范围**:
    - cluster：对集群下的容器进行网页防篡改防护
    - host：对主机下的容器进行网页防篡改防护
    
    **默认取值**:
    不涉及
  --container_wtp_info.web_app_name
    optional    string    body    **参数解释**:
    网站应用的名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --monitor_process
    optional    boolean    body    **参数解释**:
    是否对篡改行为进行进程监控
    **约束限制**:
    不涉及
    **取值范围**:
    - true：监控篡改进程
    - false：不监控篡改进程
    
    **默认取值**:
    true
  --open_protection_immediately
    optional    boolean    body    **参数解释**:
    是否立即开启防护
    **约束限制**:
    不涉及
    **取值范围**:
    - true：立即开启防护
    - false：只保存配置内容，暂不开启防护
    
    **默认取值**:
    false
  --privileged_child
    optional    boolean    body    **参数解释**:
    特权进程的子进程是否仍享有特权
    **约束限制**:
    monitor_process值为true时生效（不进行进程监控无法判断特权进程）
    **取值范围**:
    - true：特权进程的子进程依然是特权进程
    - false：特权进程的子进程不再是特权进程
    
    **默认取值**:
    false
  --privileged_process_list.[N]
    optional    array<string>    body    **参数解释**:
    特权进程路径
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    不涉及
  --protect_mode
    optional    string    body    **参数解释**:
    防护模式
    **约束限制**:
    不涉及
    **取值范围**:
    - alarm：告警模式
    - block：拦截模式
    
    **默认取值**:
    alarm
  --quota_info.charging_mode
    optional    string    body    **参数解释**:
    计费模式
    **约束限制**:
    不涉及
    **取值范围**:
    - packet_cycle：包年包月
    
    **默认取值**:
    不涉及
  --quota_info.resource_id_list.[N]
    optional    array<string>    body    **参数解释**:
    配额id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS CreateWebTamperProtectionConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS CreateWebTamperProtectionConfig --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "container_wtp_info": {
      "cluster_id": "71axxxxx-0xxf-4xxa-bd28-5exxxxx1817f",
      "cluster_label_list": [
        {
          "key": "app_name",
          "value": "test_app"
        }
      ],
      "host_id": "92axxxxx-1xx0-5xxb-3d27-5exxxxx12290",
      "protect_image_list": [
        {
          "exclude_file_types": [
            {}
          ],
          "image_name": "registry-cbu.huawei.com/scc_hss_container/hostguard",
          "image_type": "custom",
          "image_version": "3.2.22.x86_64",
          "protect_directory_info_list": [
            {
              "backup_directory": "/var/temp/wtp_backup",
              "exclude_child_directory_list": [
                {}
              ],
              "exclude_file_list": [
                {}
              ],
              "protect_directory": "/root/www"
            }
          ]
        }
      ],
      "protect_type": "cluster",
      "web_app_name": "my_web_app"
    },
    "monitor_process": true,
    "open_protection_immediately": true,
    "privileged_child": true,
    "privileged_process_list": [
      {}
    ],
    "protect_mode": "alarm",
    "quota_info": {
      "charging_mode": "packet_cycle",
      "resource_id_list": [
        {}
      ]
    },
    "type": "container_wtp"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS CreateWebTamperProtectionConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
