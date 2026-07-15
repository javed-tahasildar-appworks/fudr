Fudr – The High-Performance Food Delivery Backend

Fudr is a robust, production-ready RESTful API built in Go (Golang) that serves as the complete backend engine for a food ordering and delivery application. Engineered for speed and reliability, Fudr handles everything from user authentication to complex order routing, ensuring a seamless experience for customers, restaurants, and delivery partners.

Core API Modules:

Authentication & Authorization: Secure JWT-based user registration, login, and role-based access control (Customer, Restaurant Owner, Delivery Agent).

Restaurant & Menu Management: Full CRUD operations for restaurants, categories, menu items, pricing, and availability status.

Order Lifecycle: Comprehensive order management—from cart creation and checkout to status tracking (Pending, Confirmed, Preparing, Out for Delivery, Delivered).

Payment Processing: Secure payment intent creation and webhook handling for transaction confirmations.

Delivery Partner Assignment: Intelligent logic to match orders with nearby available delivery agents.

Built for Scale with MongoDB Atlas:
Leveraging the power of MongoDB Atlas, Fudr utilizes a flexible document-based data model to handle the diverse schemas of restaurants, dynamic menus, and nested order histories. Key database features include:

Geospatial Queries: Using MongoDB's $near and $geoWithin operators to efficiently find nearby restaurants and drivers based on real-time coordinates.

Aggregation Pipelines: Complex data computations for sales analytics, popular dishes, and delivery agent performance metrics.

Cloud Hosting: Hosted on MongoDB Atlas for automatic scaling, daily automated backups, and global low-latency reads.

Technical Highlights:

Concurrency: Built with Go's native goroutines to handle hundreds of simultaneous order requests without blocking.

Low Latency: Optimized database indexing and connection pooling ensure API response times under 100ms for critical endpoints.

Security: Implemented with bcrypt for password hashing, CORS configuration, and environment-based secret management.
