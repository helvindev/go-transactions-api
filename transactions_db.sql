-- phpMyAdmin SQL Dump
-- version 5.2.1
-- https://www.phpmyadmin.net/
--
-- Host: 127.0.0.1
-- Generation Time: Apr 18, 2026 at 10:54 AM
-- Server version: 10.4.32-MariaDB
-- PHP Version: 8.2.12

SET SQL_MODE = "NO_AUTO_VALUE_ON_ZERO";
START TRANSACTION;
SET time_zone = "+00:00";


/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!40101 SET NAMES utf8mb4 */;

--
-- Database: `transactions_db`
--

-- --------------------------------------------------------

--
-- Table structure for table `transactions`
--

CREATE TABLE `transactions` (
  `id` varchar(36) NOT NULL,
  `user_id` varchar(36) NOT NULL,
  `transaction_type` varchar(20) NOT NULL,
  `amount` bigint(20) NOT NULL,
  `remarks` text DEFAULT NULL,
  `balance_before` bigint(20) NOT NULL,
  `balance_after` bigint(20) NOT NULL,
  `status` varchar(50) NOT NULL,
  `created_date` datetime(3) DEFAULT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

--
-- Dumping data for table `transactions`
--

INSERT INTO `transactions` (`id`, `user_id`, `transaction_type`, `amount`, `remarks`, `balance_before`, `balance_after`, `status`, `created_date`) VALUES
('081fe312-dce3-4466-92b2-ac9492f19d2b', '50f52a09-2135-4687-a218-277321b7a938', 'CREDIT', 30000, 'Hadiah Ultah', 240000, 270000, 'SUCCESS', '2026-04-18 15:12:21.083'),
('0a7e4f90-7330-4990-8c64-e95d0ff67461', '50f52a09-2135-4687-a218-277321b7a938', 'CREDIT', 30000, 'Hadiah Ultah', 0, 30000, 'SUCCESS', '2026-04-18 15:12:13.109'),
('12de8cc2-b20c-409a-9d1e-6dc6c8a6e2b7', '50f52a09-2135-4687-a218-277321b7a938', 'CREDIT', 30000, 'Hadiah Ultah', 270000, 300000, 'SUCCESS', '2026-04-18 15:12:21.932'),
('1a0b35bd-4759-422a-848e-774cfee13a56', '5eb10276-c0c0-4142-afad-7c6b23f050a3', 'DEBIT', 30000, 'Hadiah Ultah', 150000, 120000, 'SUCCESS', '2026-04-18 15:12:18.872'),
('1ae7e756-46be-45db-a604-2d92a36ee24a', '5eb10276-c0c0-4142-afad-7c6b23f050a3', 'DEBIT', 30000, 'Hadiah Ultah', 180000, 150000, 'SUCCESS', '2026-04-18 15:12:18.171'),
('3dbdae63-307a-4a62-81b5-79c18703cac7', '5eb10276-c0c0-4142-afad-7c6b23f050a3', 'DEBIT', 30000, 'Hadiah Ultah', 60000, 30000, 'SUCCESS', '2026-04-18 15:12:21.082'),
('45ba7add-b91f-4fa3-8b63-6e7cc8e69742', '5eb10276-c0c0-4142-afad-7c6b23f050a3', 'DEBIT', 30000, 'Hadiah Ultah', 210000, 180000, 'SUCCESS', '2026-04-18 15:12:17.368'),
('5fa93a4e-3aaf-4c1b-84fd-57da5caa07d8', '5eb10276-c0c0-4142-afad-7c6b23f050a3', 'DEBIT', 30000, 'Hadiah Ultah', 270000, 240000, 'SUCCESS', '2026-04-18 15:12:15.184'),
('6298b1db-7cf1-4c20-a120-999efb60366b', '5eb10276-c0c0-4142-afad-7c6b23f050a3', 'DEBIT', 100000, 'Pulsa Telkomsel 100k', 500000, 400000, 'SUCCESS', '2026-04-18 13:44:35.948'),
('7b3bd5d8-73f4-48cb-84ea-bef27ef8b558', '5eb10276-c0c0-4142-afad-7c6b23f050a3', 'DEBIT', 100000, 'Pulsa Telkomsel 100k', 400000, 300000, 'SUCCESS', '2026-04-18 13:44:42.255'),
('81b23059-c22a-4599-af17-31d67a932b10', '50f52a09-2135-4687-a218-277321b7a938', 'CREDIT', 30000, 'Hadiah Ultah', 120000, 150000, 'SUCCESS', '2026-04-18 15:12:18.171'),
('873c66e6-31e4-4388-b0ee-a2827321e1a5', '5eb10276-c0c0-4142-afad-7c6b23f050a3', 'DEBIT', 30000, 'Hadiah Ultah', 300000, 270000, 'SUCCESS', '2026-04-18 15:12:13.108'),
('8a85af9f-4ed1-4ae6-a30b-96eb1299c84c', '5eb10276-c0c0-4142-afad-7c6b23f050a3', 'DEBIT', 30000, 'Hadiah Ultah', 90000, 60000, 'SUCCESS', '2026-04-18 15:12:20.396'),
('91910fae-a23a-48f6-a838-bbb90d8784e3', '50f52a09-2135-4687-a218-277321b7a938', 'CREDIT', 30000, 'Hadiah Ultah', 60000, 90000, 'SUCCESS', '2026-04-18 15:12:16.423'),
('95357764-800a-4160-a268-093be2b3e46f', '5eb10276-c0c0-4142-afad-7c6b23f050a3', 'DEBIT', 30000, 'Hadiah Ultah', 30000, 0, 'SUCCESS', '2026-04-18 15:12:21.931'),
('99abf770-d2c9-4891-b73d-9ffb1d6e07c4', '50f52a09-2135-4687-a218-277321b7a938', 'CREDIT', 30000, 'Hadiah Ultah', 90000, 120000, 'SUCCESS', '2026-04-18 15:12:17.369'),
('9cfac952-5dbe-458f-9531-55d2f9e572c7', '50f52a09-2135-4687-a218-277321b7a938', 'CREDIT', 30000, 'Hadiah Ultah', 30000, 60000, 'SUCCESS', '2026-04-18 15:12:15.185'),
('b2422f7f-89a3-4717-9729-ef479bcca29c', '50f52a09-2135-4687-a218-277321b7a938', 'CREDIT', 30000, 'Hadiah Ultah', 210000, 240000, 'SUCCESS', '2026-04-18 15:12:20.397'),
('babc68f7-0b18-4d70-8c93-92a70942427f', '5eb10276-c0c0-4142-afad-7c6b23f050a3', 'DEBIT', 30000, 'Hadiah Ultah', 120000, 90000, 'SUCCESS', '2026-04-18 15:12:19.579'),
('dd51d268-0ab2-4304-bcb1-3ec84de6a307', '5eb10276-c0c0-4142-afad-7c6b23f050a3', 'DEBIT', 30000, 'Hadiah Ultah', 240000, 210000, 'SUCCESS', '2026-04-18 15:12:16.422'),
('eb048f32-b9da-443a-a04e-7c0cd3545035', '50f52a09-2135-4687-a218-277321b7a938', 'CREDIT', 30000, 'Hadiah Ultah', 150000, 180000, 'SUCCESS', '2026-04-18 15:12:18.872'),
('ebb3df52-5d98-42f5-bb14-453f990b7f5b', '50f52a09-2135-4687-a218-277321b7a938', 'CREDIT', 30000, 'Hadiah Ultah', 180000, 210000, 'SUCCESS', '2026-04-18 15:12:19.580'),
('ff9b29df-900b-4696-854d-7e60e30b9607', '5eb10276-c0c0-4142-afad-7c6b23f050a3', 'CREDIT', 500000, 'Top Up', 0, 500000, 'SUCCESS', '2026-04-18 13:44:11.312');

-- --------------------------------------------------------

--
-- Table structure for table `users`
--

CREATE TABLE `users` (
  `id` varchar(36) NOT NULL,
  `first_name` varchar(100) NOT NULL,
  `last_name` varchar(100) NOT NULL,
  `phone_number` varchar(20) NOT NULL,
  `address` text NOT NULL,
  `pin` varchar(255) NOT NULL,
  `created_date` datetime(3) DEFAULT NULL,
  `updated_date` datetime(3) DEFAULT NULL,
  `balance` bigint(20) NOT NULL DEFAULT 0
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

--
-- Dumping data for table `users`
--

INSERT INTO `users` (`id`, `first_name`, `last_name`, `phone_number`, `address`, `pin`, `created_date`, `updated_date`, `balance`) VALUES
('50f52a09-2135-4687-a218-277321b7a938', 'Helvin', 'Laveda', '08112555012', 'Jl. Kebon Sirih No. 1', '8d969eef6ecad3c29a3a629280e686cf0c3f5d5a86aff3ca12020c923adc6c92', '2026-04-18 15:11:57.356', '2026-04-18 15:12:21.930', 300000),
('5eb10276-c0c0-4142-afad-7c6b23f050a3', 'Tom', 'Araya', '0811255501', 'Jl. Diponegoro No. 215', '8d969eef6ecad3c29a3a629280e686cf0c3f5d5a86aff3ca12020c923adc6c92', '2026-04-18 13:28:49.386', '2026-04-18 15:12:21.928', 0);

--
-- Indexes for dumped tables
--

--
-- Indexes for table `transactions`
--
ALTER TABLE `transactions`
  ADD PRIMARY KEY (`id`),
  ADD KEY `idx_transactions_user_id` (`user_id`);

--
-- Indexes for table `users`
--
ALTER TABLE `users`
  ADD PRIMARY KEY (`id`),
  ADD UNIQUE KEY `phone_number` (`phone_number`);
COMMIT;

/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
