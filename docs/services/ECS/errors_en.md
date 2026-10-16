# ECS (ECS) Error Codes

This file is the model error code table for all operations of the service ECS. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| Common.0024 |  | Limited by traffic control. | The number of concurrent requests has exceeded the upper limit. Try again later. |
| Common.0002 |  | Empty request body. | Check the request body. |
| Common.0011 |  | Invalid job ID. | Check whether the source of the job ID is correct. |
| Common.0018 |  | Invalid token, or the tenant ID in the token is different from that in the URL. | Check whether the tenant token is correct. |
| Common.0020 |  | Failed to retry the task. | Contact technical support. |
| Common.0021 |  | An error has occurred in job query. | Contact technical support. |
| Common.0022 |  | An error has occurred in job submission. | Contact technical support. |
| Common.0025 |  | An error has occurred in job query. | Contact technical support. |
| Common.0026 |  | An error occurred in AZ query. | Contact technical support. |
| Common.0999 |  | Task terminated. | Contact technical support. |
| Ecs.0000 |  | Request error. | Check the request body according to the returned error message. |
| Ecs.0001 |  | The number of ECSs has reached the maximum allowed. | Apply for a higher quota of the corresponding resource according to the returned error message. |
| Ecs.0002 |  | Failed to submit the task. | Contact technical support to locate the fault. |
| Ecs.0003 |  | You do not have permission or your balance is insufficient. | Check whether the account balance is insufficient and the account is frozen according to the returned error message. |
| Ecs.0004 |  | Authentication failed. | For details, see the returned error message or contact technical support. |
| Ecs.0005 |  | Invalid parameters. | Check whether the request body is of the correct JSON structure according to the API reference. |
| Ecs.0006 |  | No product ID in the Marketplace image. | Check image parameter. |
| Ecs.0007 |  | Invalid image attributes. | Adjust the specifications or image type. |
| Ecs.0008 |  | Invalid flavor attributes. | Contact technical support to check whether the flavor registration is valid. |
| Ecs.0009 |  | Flavor not change. | Selecting a Flavor Different from the Original Flavor When Changing an ECS Flavor. |
| Ecs.0010 |  | The private IP address is already in use. | Change the port. |
| Ecs.0011 |  | Failed to meet password complexity requirements. | Check the password length and change the password. |
| Ecs.0012 |  | The number of IP addresses in the subnet is insufficient. | Check whether the floating IP addresses of the subnet are used up. |
| Ecs.0013 |  | Insufficient EIP quota. | Apply for a higher EIP quota because the EIP quota is insufficient. |
| Ecs.0014 |  | Invalid VPC parameters. | Check whether the subnets belong to the same VPC. |
| Ecs.0015 |  | The disk of this type is not applicable to the ECS. | Check whether the volume type matches the flavor. |
| Ecs.0016 |  | 1. OBTAZ role verify fail: not allowed role.
 2. token role %s is forbidden to perform this action. | Apply for the OBT permission or change the specifications. |
| Ecs.0018 |  | Flavor sold out. | Change another flavor. |
| Ecs.0019 |  | Flavor abandoned. | Change another flavor. |
| Ecs.0021 |  | Insufficient EVS disk quota. | Apply for a higher EVS disk quota. |
| Ecs.0022 |  | The number of ECSs in the ECS group exceeded the upper limit. | Apply for a higher ECS quota for an ECS group. |
| Ecs.0023 |  | Invalid token, or the tenant ID in the token is different from that in the URL. | Apply for a valid token or check the tenant ID in the URL. |
| Ecs.0025 |  |  |  |
| Ecs.0027 |  | Private flavor. | Change another flavor. |
| Ecs.0028 |  | The blacklisted user configured in the flavor is not allowed to use the flavor. | Change another flavor. |
| Ecs.0029 |  |  |  |
| Ecs.0030 |  |  |  |
| Ecs.0031 |  |  |  |
| Ecs.0032 |  |  |  |
| Ecs.0034 |  |  |  |
| Ecs.0036 |  |  |  |
| Ecs.0037 |  |  |  |
| Ecs.0038 |  |  |  |
| Ecs.0039 |  |  |  |
| Ecs.0041 |  |  |  |
| Ecs.0042 |  |  |  |
| Ecs.0043 |  |  |  |
| Ecs.0044 |  |  |  |
| Ecs.0045 |  |  |  |
| Ecs.0046 |  |  |  |
| Ecs.0048 |  |  |  |
| Ecs.0049 |  |  |  |
| Ecs.0050 |  |  |  |
| Ecs.0051 |  |  |  |
| Ecs.0052 |  |  |  |
| Ecs.0053 |  |  |  |
| Ecs.0056 |  | PDP authentication failed | Configure corresponding permissions |
| Ecs.0057 |  | The disk has been attached to the ECS. | Attach a new disk to the ECS. |
| Ecs.0058 |  | The provideId of the image does not match the account ID. | Check the account permission and image. |
| Ecs.0062 |  | The flavor does not allow to set the NIC driver type. | Change another flavor. |
| Ecs.0064 |  | Inconsistent VPC ID in the request body from that in the primary NIC. | Adjust the NIC parameter settings. |
| Ecs.0066 |  | Restricted due to lack of real-name authentication. | Check whether the account is restricted due to lack of real-name authentication. |
| Ecs.0067 |  | Restricted due to insufficient balance. | Check whether the account is restricted due to insufficient balance. |
| Ecs.0068 |  | Restricted due to a non-partner. | Check whether the account is restricted due to a non-partner. |
| Ecs.0069 |  | Restricted due to incomplete payment information. | Check whether the payment information of the account is complete. |
| Ecs.0070 |  | Restricted because account budget of the enterprise department is insufficient. | Check whether the budget of the enterprise department account is sufficient. |
| Ecs.0071 |  | Restricted due to a malicious account. | Restricted due to a malicious account. |
| Ecs.0073 |  | The system disk is being backed up. | You are not allowed to delete a system disk that is being backed up. |
| Ecs.0074 |  | Windows images are unavailable to external users. | External users, including non-internal users and non-third-party users, are not allowed to purchase Windows images. |
| Ecs.0075 |  | Partners can purchase only Windows images. | Purchase only Windows images. |
| Ecs.0100 |  | The ECS status does not meet requirements. | The ECS in the current state does not support this operation. Try again later. |
| Ecs.0101 |  | Abnormal system disk status. | For details, contact technical support. |
| Ecs.0102 |  | The system disk status does not allow the disk to be detached. | Check the status of the system disk. |
| Ecs.0103 |  | The disk is unavailable. | Check the disk status or contact technical support to change the disk status. |
| Ecs.0104 |  | Insufficient number of ECS slots for attaching disks. | Adjust the number of attached disks. |
| Ecs.0105 |  | Failed to query the system disk of the ECS. | Check whether the ECS has a system disk attached. |
| Ecs.0106 |  | Abnormal network status. | Contact technical support for fault locating. |
| Ecs.0111 |  | The disk is not in the attachment list. | Check whether the selected disk has been attached to the ECS, or replace the disk. |
| Ecs.0112 |  | The ECS is not of pay-per-use type, and it cannot be migrated. | For details, see the returned error message or contact technical support. |
| Ecs.0118 |  | The number of tasks in a batch is greater than the upper limit. | Check the number of ECSs in the batch. |
| Ecs.0119 |  | An ECS cannot be attached with an encrypted disk with a disabled key. | Change the key status. |
| Ecs.0120 |  | The yearly/monthly ECS is not allowed to rebuild. | For details, see the returned error message or contact technical support. |
| Ecs.0201 |  | Failed to create the NIC. | For details, see the returned error message or contact technical support. |
| Ecs.0202 |  | Failed to create the system disk. | For details, see the returned error message or contact technical support. |
| Ecs.0203 |  | Failed to create the data disk. | For details, see the returned error message or contact technical support. |
| Ecs.0204 |  | Failed to create the ECS. | For details, see the returned error message or contact technical support. |
| Ecs.0205 |  | Failed to attach the data disk. | For details, see the returned error message or contact technical support. |
| Ecs.0207 |  | Failed to modify the ECS specifications. | For details, see the returned error message or contact technical support. |
| Ecs.0208 |  | System error (failed to update metadata). | For details, see the returned error message or contact technical support. |
| Ecs.0209 |  | Failed to confirm the ECS specifications modification. | For details, see the returned error message or contact technical support. |
| Ecs.0210 |  | System error. | For details, see the returned error message or contact technical support. |
| Ecs.0211 |  | Failed to create the NIC. | For details, see the returned error message or contact technical support. |
| Ecs.0212 |  | Failed to allocate the private IP address. | For details, contact technical support. |
| Ecs.0213 |  | Failed to update the port attributes. | For details, see the returned error message or contact technical support. |
| Ecs.0214 |  | Failed to create the network. | For details, see the returned error message or contact technical support. |
| Ecs.0216 |  | Failed to create the subnet. | For details, see the returned error message or contact technical support. |
| Ecs.0217 |  | Failed to attach the NIC. | Contact technical support to locate the fault. |
| Ecs.0219 |  | Failed to create the ECS. | For details, see the returned error message or contact technical support. |
| Ecs.0221 |  | Failed to migrate the ECS. | For details, see the returned error message or contact technical support. |
| Ecs.0226 |  | Failed to start the ECS. | For details, see the returned error message or contact technical support. |
| Ecs.0235 |  | KVM virtualization type specifications, does not support snapshot mode full machine image, uses SCSI type system disk | Specifications using QingTian architecture |
| Ecs.0227 |  | Failed to reboot the ECS. | For details, see the returned error message or contact technical support. |
| Ecs.0301 |  | Failed to query the ECS. | For details, see the returned error message or contact technical support. |
| Ecs.0302 |  | Failed to query the ECS quota of the tenant. | For details, see the returned error message or contact technical support. |
| Ecs.0303 |  | Failed to query the specifications. | For details, see the returned error message or contact technical support. |
| Ecs.0304 |  | Failed to query the image. | Contact technical support to check whether the image has been correctly registered or to check other causes. |
| Ecs.0306 |  | Failed to query the backup. | For details, see the returned error message or contact technical support. |
| Ecs.0307 |  | Failed to query the port. | For details, see the returned error message or contact technical support. |
| Ecs.0308 |  | Failed to query the ECS quota of the tenant. | For details, see the returned error message or contact technical support. |
| Ecs.0309 |  | Failed to query the NIC QoS. | For details, see the returned error message or contact technical support. |
| Ecs.0310 |  | System error. | For details, see the returned error message or contact technical support. |
| Ecs.0311 |  | Failed to query the volume type. | For details, see the returned error message or contact technical support. |
| Ecs.0313 |  | Failed to query the ECS group. | For details, see the returned error message or contact technical support. |
| Ecs.0314 |  | Failed to obtain the key pair. | For details, see the returned error message or contact technical support. |
| Ecs.0315 |  | Failed to obtain the automatic recovery status. | For details, see the returned error message or contact technical support. |
| Ecs.0319 |  | Insufficient flavor capacity. | Apply for expanding the flavor capacity. |
| Ecs.0401 |  | Failed to undo the operation performed on the port. | For details, see the returned error message or contact technical support. |
| Ecs.0402 |  | Failed to undo the operation performed on the system disk. | Contact Cinder technical support to locate the fault. |
| Ecs.0403 |  | Failed to undo the operation performed on the ECS. | Contact technical support to locate the fault. |
| Ecs.0405 |  | Failed to undo the operation performed on the data disk. | For details, see the returned error message or contact technical support. |
| Ecs.0501 |  | Failed to delete the ECS. | Try again later or contact technical support. |
| Ecs.0502 |  | Failed to delete the private IP address. | For details, see the returned error message or contact technical support. |
| Ecs.0503 |  | Failed to query the system volume. | For details, see the returned error message or contact technical support. |
| Ecs.0507 |  | Failed to delete the NIC. | Check the NIC type. |
| Ecs.0510 |  | Yearly/Monthly ECSs do not support changing OSs. | The ECSs created using a Marketplace image and billed in yearly/monthly mode do not support changing OSs. |
| Ecs.0513 |  | Common users are not allowed to delete yearly/monthly ECSs. | For details, see the returned error message or contact technical support. |
| Ecs.0605 |  | The ECS has been locked. | Check whether the ECS has been locked. If so, unlock it before performing other operations. |
| Ecs.0610 |  | Resetting the password failed. | Try again later or contact technical support. |
| Ecs.0611 |  | Requesting for a batch operation failed. | Rectify the fault based on the returned error information and submit the request again. |
| Ecs.0612 |  | Failed to check whether plug-ins have been installed on an ECS. | Try again later or contact technical support. |
| Ecs.0613 |  | No plug-ins have been installed on the ECS. | Install desired plug-ins. |
| Ecs.0616 |  | Failed to modify an ECS. | Try again later or contact technical support. |
| Ecs.0701 |  | Failed to query the order or product. | Contact technical support to locate the fault. |
| Ecs.0702 |  | Failed to query the price. | An error has occurred on the price query API. Contact technical support. |
| Ecs.0703 |  | The price provided by the user is less than the current price. | The price provided by the user is less than the market price of the spot ECS. Increase the price for the spot ECS. |
| Ecs.0704 |  | Spot ECS specifications cannot be modified. | The specifications of a spot ECS cannot be modified. |
| Ecs.0705 |  | Automatic recovery cannot be enabled on a spot ECS. | Automatic recovery cannot be enabled on a spot ECS. |
| Ecs.0802 |  |  |  |
| Ecs.0803 |  |  |  |
| Ecs.0804 |  |  |  |
| Ecs.0805 |  |  |  |
| Ecs.0806 |  |  |  |
| Ecs.0807 |  |  |  |
| Ecs.0808 |  |  |  |
| Ecs.0809 |  |  |  |
| Ecs.0810 |  | The ECS flavor is the same as the target flavor. | change another flavor |
| Ecs.0811 |  | The flavor cannot be switched from Xen to KVM. | Install a driver script. |
| Ecs.0901 |  |  |  |
| Ecs.0902 |  |  |  |
| Ecs.0903 |  |  |  |
| Ecs.0904 |  |  |  |
| Ecs.0905 |  |  |  |
| Ecs.0906 |  |  |  |
| Ecs.0907 |  |  |  |
| Ecs.0908 |  |  |  |
| Ecs.0909 |  |  |  |
| Ecs.0910 |  |  |  |
| Ecs.0911 |  |  |  |
| Ecs.0912 |  |  |  |
| Ecs.0913 |  |  |  |
| Ecs.0914 |  |  |  |
| Ecs.0915 |  |  |  |
| Ecs.0919 |  | The port does not allow attaching. | Change the port. |
| Ecs.1000 |  | Failed to access the OpenStack. | Failed to call Nova APIs. Contact technical support. |
| Ecs.1001 |  | OpenStack access error. | The abnormal ECS is caused by an OpenStack error. In such an event, contact technical support. |
| Ecs.1002 |  | OpenStack access timed out. | The task timed out. For details, contact technical support. |
| Ecs.1100 |  | Failed to access the IAM. | For details, see the returned error message or contact technical support. |
| Ecs.1200 |  | Failed to access the VPC. | For details, see the returned error message or contact technical support. |
| Ecs.1201 |  | VPC access timed out. | The task timed out. For details, contact technical support. |
| Ecs.1300 |  | EVS access timed out. | For details, see the returned error message or contact technical support. |
| Ecs.7000 |  | Failed to create an order. | Check whether the account balance is sufficient for the order, whether there is an order to be paid, whether the order is being processed, or contact technical support. |
| Common.0013 |  | Invalid token. | Check whether the tenant token is correct. |
| Ecs.0110 |  | Operations are prohibited on the client due to permissions. | You do not have the permission to perform such an operation. Check token permissions. For details, see the error message returned by the API. |
| Pdp.0001 |  | 1、IAM3.0 API authentication failed. 
2、IAM5.0 API authentication failed. | Add permissions on IAM. For details, see API permissions. |
| Ecs.0114 |  | The ECS cannot be detected. | Check whether the ECS has been created. |
| Ecs.0614 |  | The ECS cannot be detected. | Check whether the ECS exists. |
| Common.0001 |  | A system exception occurred. | For details, see the returned error message or contact technical support. |
| Ecs.0615 |  | An error has occurred in the request from an ECS. | Contact technical support to locate the fault. |
| Ecs.0603 |  | Other commands are being executed. Try again 1 minute later. | Try again 1 minute later. |
| Ecs.0083 |  | The destruction time has expired | Check the request body according to the returned error message. |
| Ecs.0084 |  | The cycle instance auto_terminate_time is must empty. | Check the request body according to the returned error message. |
| Ecs.0081 |  | The scheduled destruction function is not supported. | Check the request body according to the returned error message. |
| Ecs.0082 |  | The automatic release format is wrong. Need to use UTC time, the format is: yyyy-MM-ddTHH:mm:ssZ | Check the request body according to the returned error message. |
| Ecs.0320 |  | query availability zones detail failed | For details, see the returned error message or contact technical support. |
| Ecs.0321 |  | Failed to query cloud server console log | For details, see the returned error message or contact technical support. |
| Ecs.0121 |  | Failed to mount volume. The fault domains of the virtual machine and the volume are inconsistent | Select the volume that matches the fault domain of the virtual machine to mount |
| Ecs.0617 |  | Failed to modify the attributes of the disk mounted on the cloud server | For details, see the returned error message or contact technical support. |
| Ecs.0017 |  | The cloud server to which the system disk or data disk belongs is different from the cloud server to be mounted | Please check whether the __system__server_id in the volume metadata is the same as the uuid of the virtual machine to be mounted |
| Ecs.0076 |  | The duration of the purchased Spot instance exceeds the maximum limit | Please adjust the duration of buying Spot Instances |
| Ecs.0077 |  | The number of "Spot Instance Duration" purchased exceeds the maximum limit | Please adjust the number of "spot instance duration" purchased |
| Ecs.0706 |  | RIs cannot be split or combined. | Please contact customer service for positioning |
| Ecs.0707 |  | The purchased product does not exist | Please contact customer service for positioning |
| Ecs.0618 |  | Failed to change the IP address of the ECS NIC. | Please contact customer service for positioning |
| Ecs.0085 |  | The server does not have the interface. | Change the port. |
| Ecs.0086 |  | The interface is not the primary interface. | Change the port. |
| Ecs.0089 |  | Tag policy compliance verification failed. | Please check the tag policy or contact technical support. |
| Ecs.0090 |  | Image license type is BYOL, the BYOL feature is not supported at this time. | Please change the image or contact technical support. |
| Ecs.0322 |  | Subnet query failed. | Please contact customer service for positioning |
| Ecs.0323 |  | Failed to query the NIC attached to the ECS. | Please contact customer service for positioning |
| Common.1503 |  | Limited by API traffic control. | Too many APIs are being executed. Try again later. |
| Ecs.0812 |  | The driver needs to be installed when the current flavor is changed to the target flavor. | Install the driver script, For details, see Linux system:https://support.huaweicloud.com/usermanual-ecs/ecs_03_0179.html, Windows system:https://support.huaweicloud.com/usermanual-ecs/ecs_03_0178.html |
| Ecs.0813 |  | Risks exist when the current flavor is switched to the target flavor. | After the driver is installed, the input parameter force is transferred and the value is true to ignore the risk. |
| Ecs.0133 |  | Volume attachment resource status is abnormal. | Please try another instance. |
| Ecs.0134 |  | Volume detachment resource status is abnormal. | The virtual machine or volume status is abnormal. Please try again later or contact technical support. |
| Ecs.0238 |  | Volume detachment timed out. | The virtual machine or volume status is abnormal. Please try again later or contact technical support. |
| Ecs.0620 |  | Volume attachment timed out. | Please try again later or contact technical support. |
| Ecs.0078 |  | The operation is not supported on IES. | For details, see the returned error message or contact technical support. |
| Ecs.0129 |  | The volume status is locked. | Please check the volume status. |
| Ecs.0223 |  | Failed to query volume metadata. | For details, see the returned error message or contact technical support. |
| Ecs.0316 |  | Query volume detail fail. | For details, see the returned error message or contact technical support. |
| Ecs.0326 |  | Server has incomplete scheduled resize event. | Please wait for the scheduled resize event to complete. |
| Ecs.0708 |  | Failed to query CBC marketplace product. | For details, see the returned error message or contact technical support. |
| Ecs.0925 |  | Volume type or related parameters are illegal. | Please check the volume type and related parameters. |
| Common.0035 |  | Failed to call out bound service. | For details, see the returned error message or contact technical support. |

