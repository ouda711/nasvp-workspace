import Link from "next/link";

export default function Home() {
  return (
    <div className="min-h-screen bg-gradient-to-br from-blue-50 to-indigo-100">
      <nav className="bg-white shadow-sm">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="flex justify-between h-16">
            <div className="flex items-center">
              <h1 className="text-2xl font-bold text-indigo-600">NASVP</h1>
              <span className="ml-2 text-sm text-gray-600">National Airbnb Safety & Verification Platform</span>
            </div>
            <div className="flex items-center space-x-4">
              <Link href="/property-owner/register" className="text-gray-700 hover:text-indigo-600">
                Register Property
              </Link>
              <Link href="/guest/verify" className="text-gray-700 hover:text-indigo-600">
                Guest Verification
              </Link>
              <Link href="/dashboard" className="text-gray-700 hover:text-indigo-600">
                Dashboard
              </Link>
            </div>
          </div>
        </div>
      </nav>

      <main className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-12">
        <div className="text-center mb-12">
          <h2 className="text-4xl font-bold text-gray-900 mb-4">
            Secure Digital Safety for Short-Term Rentals
          </h2>
          <p className="text-xl text-gray-600 max-w-3xl mx-auto">
            A centralized platform integrating property verification, guest identity verification,
            smart access control, emergency detection, and law-enforcement collaboration.
          </p>
        </div>

        <div className="grid md:grid-cols-3 gap-6 mb-12">
          <div className="bg-white rounded-lg shadow-md p-6">
            <div className="text-3xl mb-4">🔐</div>
            <h3 className="text-xl font-semibold mb-2">Secure Onboarding</h3>
            <p className="text-gray-600">
              Property owners and guests go through comprehensive KYC verification
              including National ID, KRA PIN, and police clearance checks.
            </p>
          </div>

          <div className="bg-white rounded-lg shadow-md p-6">
            <div className="text-3xl mb-4">🚪</div>
            <h3 className="text-xl font-semibold mb-2">Smart Access Control</h3>
            <p className="text-gray-600">
              Time-limited access codes linked to verified identities. Every entry
              and exit is logged for complete traceability.
            </p>
          </div>

          <div className="bg-white rounded-lg shadow-md p-6">
            <div className="text-3xl mb-4">🚨</div>
            <h3 className="text-xl font-semibold mb-2">Rapid Response</h3>
            <p className="text-gray-600">
              IoT sensors and panic buttons trigger immediate alerts to police
              and security services with complete incident timelines.
            </p>
          </div>
        </div>

        <div className="bg-white rounded-lg shadow-lg p-8">
          <h3 className="text-2xl font-semibold mb-6 text-center">Get Started</h3>
          <div className="grid md:grid-cols-2 gap-6">
            <Link
              href="/property-owner/register"
              className="block p-6 border-2 border-indigo-200 rounded-lg hover:border-indigo-500 hover:bg-indigo-50 transition-colors"
            >
              <h4 className="text-lg font-semibold text-indigo-600 mb-2">Property Owner</h4>
              <p className="text-gray-600">
                Register your property and complete verification to start hosting safely.
              </p>
            </Link>

            <Link
              href="/guest/verify"
              className="block p-6 border-2 border-indigo-200 rounded-lg hover:border-indigo-500 hover:bg-indigo-50 transition-colors"
            >
              <h4 className="text-lg font-semibold text-indigo-600 mb-2">Guest</h4>
              <p className="text-gray-600">
                Complete identity verification to book and access properties securely.
              </p>
            </Link>
          </div>
        </div>
      </main>
    </div>
  );
}
